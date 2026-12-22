// Package voice turns the WebM recordings that browsers make into the Ogg
// Opus files that chat networks expect for voice messages. The sound itself
// is copied as it is: only the container changes, so no codec is needed.
package voice

import (
	"encoding/binary"
	"errors"
	"io"
	"time"
)

// ErrFormat is returned when the input is not a WebM file with Opus sound.
var ErrFormat = errors.New("this recording is not in a format Atrium can send")

// EBML element IDs, see the Matroska specification.
const (
	idEBML         = 0x1A45DFA3
	idSegment      = 0x18538067
	idTracks       = 0x1654AE6B
	idTrackEntry   = 0xAE
	idCodecPrivate = 0x63A2
	idCluster      = 0x1F43B675
	idSimpleBlock  = 0xA3
	idBlockGroup   = 0xA0
	idBlock        = 0xA1
)

const (
	sampleRate     = 48000
	packetsPerPage = 50
)

type recording struct {
	head    []byte // the OpusHead packet
	packets [][]byte
}

// WebMToOgg converts a recording and returns how long it lasts.
func WebMToOgg(webm []byte, w io.Writer) (time.Duration, error) {
	var rec recording
	if id, _, n := element(webm); n == 0 || id != idEBML {
		return 0, ErrFormat
	}
	if err := rec.parse(webm); err != nil {
		return 0, err
	}
	if len(rec.head) < 19 || string(rec.head[:8]) != "OpusHead" || len(rec.packets) == 0 {
		return 0, ErrFormat
	}
	return rec.write(w)
}

// element reads an element header: ID, content size (-1 when unknown) and
// the length of the header itself, 0 when there is none.
func element(b []byte) (id uint32, size int64, n int) {
	if len(b) == 0 || b[0] == 0 {
		return 0, 0, 0
	}
	idLen := 1
	for mask := byte(0x80); idLen <= 4 && b[0]&mask == 0; mask >>= 1 {
		idLen++
	}
	if idLen > 4 || len(b) <= idLen {
		return 0, 0, 0
	}
	for _, c := range b[:idLen] {
		id = id<<8 | uint32(c)
	}
	first, sizeLen, mask := b[idLen], 1, byte(0x80)
	for ; mask != 0 && first&mask == 0; mask >>= 1 {
		sizeLen++
	}
	if mask == 0 || len(b) < idLen+sizeLen {
		return 0, 0, 0
	}
	size = int64(first &^ mask)
	unknown := first&^mask == mask-1
	for _, c := range b[idLen+1 : idLen+sizeLen] {
		size = size<<8 | int64(c)
		unknown = unknown && c == 0xFF
	}
	if unknown {
		size = -1
	}
	return id, size, idLen + sizeLen
}

func (rec *recording) parse(b []byte) error {
	for len(b) > 0 {
		id, size, n := element(b)
		if n == 0 {
			return ErrFormat
		}
		b = b[n:]
		switch id {
		case idSegment, idCluster, idTracks, idTrackEntry, idBlockGroup:
			// Look inside: the content simply follows. That also handles live
			// recordings, where the size of these is not known.
			continue
		}
		if size < 0 {
			return ErrFormat
		}
		if size > int64(len(b)) {
			return nil // cut off at the end; what came before is fine
		}
		body := b[:size]
		b = b[size:]
		switch id {
		case idCodecPrivate:
			if rec.head == nil {
				rec.head = body
			}
		case idSimpleBlock, idBlock:
			// Track number (one byte here), 2 bytes time, 1 byte flags.
			if len(body) < 5 || body[0]&0x80 == 0 || body[3]&0x06 != 0 {
				return ErrFormat
			}
			rec.packets = append(rec.packets, body[4:])
		}
	}
	return nil
}

// samples is the length of an Opus packet at 48 kHz (RFC 6716, section 3.1).
func samples(p []byte) int {
	if len(p) == 0 {
		return 0
	}
	config := int(p[0] >> 3)
	var frame int
	switch {
	case config < 12:
		frame = [4]int{480, 960, 1920, 2880}[config&3]
	case config < 16:
		frame = [2]int{480, 960}[config&1]
	default:
		frame = [4]int{120, 240, 480, 960}[config&3]
	}
	switch p[0] & 3 {
	case 0:
		return frame
	case 1, 2:
		return 2 * frame
	}
	if len(p) < 2 {
		return 0
	}
	return int(p[1]&0x3F) * frame
}

func (rec *recording) write(w io.Writer) (time.Duration, error) {
	out := oggWriter{w: w, serial: 0x41747269}
	tags := []byte("OpusTags\x06\x00\x00\x00Atrium\x00\x00\x00\x00")
	out.page([][]byte{rec.head}, 0, 2)
	out.page([][]byte{tags}, 0, 0)
	total := 0
	for i := 0; i < len(rec.packets); i += packetsPerPage {
		part := rec.packets[i:min(i+packetsPerPage, len(rec.packets))]
		var flags byte
		if i+packetsPerPage >= len(rec.packets) {
			flags = 4
		}
		for _, p := range part {
			total += samples(p)
		}
		out.page(part, uint64(total), flags) // #nosec G115 -- a sum of small positive numbers
	}
	preSkip := int(binary.LittleEndian.Uint16(rec.head[10:12]))
	return time.Duration(max(0, total-preSkip)) * time.Second / sampleRate, out.err
}

type oggWriter struct {
	w      io.Writer
	serial uint32
	seq    uint32
	err    error
}

// page writes whole packets as one page. With 20 ms packets, 50 of them stay
// far below the limit of 255 segments; bigger ones are split over pages.
func (o *oggWriter) page(packets [][]byte, granule uint64, flags byte) {
	segments := 0
	for _, p := range packets {
		segments += len(p)/255 + 1
	}
	if segments > 255 {
		if len(packets) == 1 {
			o.err = ErrFormat
			return
		}
		half := len(packets) / 2
		// No packet ends the first page's time exactly; "unknown" is allowed.
		o.page(packets[:half], granule, flags&^4)
		o.page(packets[half:], granule, flags)
		return
	}
	buf := make([]byte, 27, 27+segments)
	copy(buf, "OggS")
	buf[5] = flags
	binary.LittleEndian.PutUint64(buf[6:], granule)
	binary.LittleEndian.PutUint32(buf[14:], o.serial)
	binary.LittleEndian.PutUint32(buf[18:], o.seq)
	buf[26] = byte(segments) // #nosec G115 -- at most 255, checked above
	for _, p := range packets {
		n := len(p)
		for ; n >= 255; n -= 255 {
			buf = append(buf, 255)
		}
		buf = append(buf, byte(n)) // #nosec G115 -- below 255
	}
	for _, p := range packets {
		buf = append(buf, p...)
	}
	binary.LittleEndian.PutUint32(buf[22:], checksum(buf))
	o.seq++
	if o.err == nil {
		_, o.err = o.w.Write(buf)
	}
}

var crcTable = func() (t [256]uint32) {
	for i := range t {
		r := uint32(i) << 24 // #nosec G115 -- i is below 256
		for range 8 {
			if r&0x80000000 != 0 {
				r = r<<1 ^ 0x04C11DB7
			} else {
				r <<= 1
			}
		}
		t[i] = r
	}
	return t
}()

func checksum(b []byte) (crc uint32) {
	for _, c := range b {
		crc = crc<<8 ^ crcTable[byte(crc>>24)^c]
	}
	return crc
}
