package voice

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
	"time"
)

var unknown = []byte{0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}

func el(id uint32, body []byte) []byte {
	raw := binary.BigEndian.AppendUint32(nil, id)
	raw = bytes.TrimLeft(raw, "\x00")
	raw = append(raw, 0x08) // a five byte size
	raw = binary.BigEndian.AppendUint32(raw, uint32(len(body)))
	return append(raw, body...)
}

func open(id uint32) []byte {
	return append(binary.BigEndian.AppendUint32(nil, id), unknown...)
}

// record builds what a browser records: unknown sizes and SimpleBlocks.
func record(packets int) []byte {
	head := []byte("OpusHead\x01\x01\x38\x01\x80\xbb\x00\x00\x00\x00\x00")
	out := el(idEBML, []byte{0x42, 0x86, 0x81, 1})
	out = append(out, open(idSegment)...)
	out = append(out, el(idTracks, el(idTrackEntry, el(idCodecPrivate, head)))...)
	out = append(out, open(idCluster)...)
	for i := range packets {
		// TOC 0xF8: one 20 ms frame.
		out = append(out, el(idSimpleBlock, append([]byte{0x81, 0, 0, 0x80, 0xF8}, bytes.Repeat([]byte{byte(i)}, 300)...))...)
	}
	return out
}

func TestWebMToOgg(t *testing.T) {
	var out bytes.Buffer
	d, err := WebMToOgg(record(101), &out)
	if err != nil {
		t.Fatal(err)
	}
	if want := 101*20*time.Millisecond - 312*time.Second/sampleRate; d.Round(time.Millisecond) != want.Round(time.Millisecond) {
		t.Errorf("duration %v, want %v", d, want)
	}
	b, packets, pages := out.Bytes(), 0, 0
	for len(b) > 0 {
		if string(b[:4]) != "OggS" {
			t.Fatal("not an Ogg page")
		}
		n := int(b[26])
		size := 27 + n
		for _, seg := range b[27 : 27+n] {
			size += int(seg)
			if seg < 255 {
				packets++
			}
		}
		page := bytes.Clone(b[:size])
		want := binary.LittleEndian.Uint32(page[22:])
		copy(page[22:26], []byte{0, 0, 0, 0})
		if got := checksum(page); got != want {
			t.Errorf("page %d: checksum %x, want %x", pages, got, want)
		}
		last := size == len(b)
		if (page[5]&4 != 0) != last {
			t.Errorf("page %d: wrong end flag", pages)
		}
		b = b[size:]
		pages++
	}
	if packets != 103 {
		t.Errorf("%d packets, want 101 and two headers", packets)
	}
}

func TestChecksum(t *testing.T) {
	if got := checksum([]byte("123456789")); got != 0x89A1897F {
		t.Errorf("got %x", got)
	}
}

func TestRejectsOtherFormats(t *testing.T) {
	for _, in := range [][]byte{nil, []byte("RIFF....WAVE"), []byte("OggS"), record(0), record(1)[:20]} {
		if _, err := WebMToOgg(in, &bytes.Buffer{}); !errors.Is(err, ErrFormat) {
			t.Errorf("%.10q: got %v", in, err)
		}
	}
}

func FuzzWebMToOgg(f *testing.F) {
	f.Add(record(3))
	f.Fuzz(func(_ *testing.T, in []byte) {
		_, _ = WebMToOgg(in, &bytes.Buffer{})
	})
}
