// Package backup makes one encrypted file of everything the core keeps, and puts it back.
//
// The file is a gzipped tar in 64 KiB pieces, each sealed with XChaCha20-Poly1305. The key comes
// from the password with Argon2id. Every piece has its number and an end mark in its nonce, so a
// file that was cut short, reordered or changed is refused, never half restored.
package backup

import (
	"bytes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/text/unicode/norm"
)

const (
	magic     = "ATRIUM-BACKUP-1\n"
	saltSize  = 16
	pieceSize = 64 << 10
	// The nonce is a random prefix, the number of the piece and the end mark.
	prefixSize = chacha20poly1305.NonceSizeX - 8 - 1
	headerSize = len(magic) + saltSize + prefixSize
	// MinPassword is the shortest password that is accepted for a new backup.
	MinPassword = 10
)

var (
	// ErrPassword also covers damage to the first piece: the two look the same.
	ErrPassword = errors.New("the password is wrong, or this file is damaged")
	ErrDamaged  = errors.New("this backup is damaged or not complete")
	ErrNotOurs  = errors.New("this is not an Atrium backup")
)

func newAEAD(password string, salt []byte) (cipher.AEAD, error) {
	// NFKC: the same password typed on another system gives the same bytes.
	key := argon2.IDKey([]byte(norm.NFKC.String(password)), salt, 3, 64*1024, 4, chacha20poly1305.KeySize)
	return chacha20poly1305.NewX(key)
}

func nonce(prefix []byte, n uint64, last bool) []byte {
	out := make([]byte, 0, chacha20poly1305.NonceSizeX)
	out = append(out, prefix...)
	out = binary.BigEndian.AppendUint64(out, n)
	if last {
		return append(out, 1)
	}
	return append(out, 0)
}

// sealer encrypts what is written to it. Close writes the end; without it the file is refused.
type sealer struct {
	w      io.Writer
	aead   cipher.AEAD
	header []byte
	buf    []byte
	n      uint64
}

func newSealer(w io.Writer, password string) (*sealer, error) {
	header := make([]byte, headerSize)
	copy(header, magic)
	if _, err := rand.Read(header[len(magic):]); err != nil {
		return nil, err
	}
	aead, err := newAEAD(password, header[len(magic):len(magic)+saltSize])
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(header); err != nil {
		return nil, err
	}
	return &sealer{w: w, aead: aead, header: header, buf: make([]byte, 0, pieceSize)}, nil
}

func (s *sealer) flush(last bool) error {
	_, err := s.w.Write(s.aead.Seal(nil, nonce(s.header[len(magic)+saltSize:], s.n, last), s.buf, s.header))
	s.n++
	s.buf = s.buf[:0]
	return err
}

func (s *sealer) Write(p []byte) (int, error) {
	total := len(p)
	for len(p) > 0 {
		// A full piece is only written when more follows, so the last one can carry the end mark.
		if len(s.buf) == pieceSize {
			if err := s.flush(false); err != nil {
				return 0, err
			}
		}
		n := min(len(p), pieceSize-len(s.buf))
		s.buf = append(s.buf, p[:n]...)
		p = p[n:]
	}
	return total, nil
}

func (s *sealer) Close() error { return s.flush(true) }

// opener decrypts what sealer made. It returns io.EOF only after the piece with the end mark.
type opener struct {
	r      io.Reader
	aead   cipher.AEAD
	header []byte
	in     []byte
	ahead  []byte
	plain  bytes.Reader
	n      uint64
	done   bool
}

func newOpener(r io.Reader, password string) (*opener, error) {
	header := make([]byte, headerSize)
	if _, err := io.ReadFull(r, header); err != nil || string(header[:len(magic)]) != magic {
		return nil, ErrNotOurs
	}
	aead, err := newAEAD(password, header[len(magic):len(magic)+saltSize])
	if err != nil {
		return nil, err
	}
	o := &opener{r: r, aead: aead, header: header, in: make([]byte, pieceSize+aead.Overhead())}
	// One byte ahead tells whether a full piece is the last one.
	o.ahead = make([]byte, 0, 1)
	return o, o.next()
}

func (o *opener) next() error {
	n := copy(o.in, o.ahead)
	o.ahead = o.ahead[:0]
	m, err := io.ReadFull(o.r, o.in[n:])
	n += m
	last := errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
	if err != nil && !last {
		return err
	}
	if !last {
		one := make([]byte, 1)
		switch _, err = io.ReadFull(o.r, one); {
		case errors.Is(err, io.EOF):
			last = true
		case err != nil:
			return err
		default:
			o.ahead = append(o.ahead, one[0])
		}
	}
	plain, err := o.aead.Open(nil, nonce(o.header[len(magic)+saltSize:], o.n, last), o.in[:n], o.header)
	if err != nil {
		if o.n == 0 {
			return ErrPassword
		}
		return ErrDamaged
	}
	o.n++
	o.done = last
	o.plain.Reset(plain)
	return nil
}

func (o *opener) Read(p []byte) (int, error) {
	for o.plain.Len() == 0 {
		if o.done {
			return 0, io.EOF
		}
		if err := o.next(); err != nil {
			return 0, err
		}
	}
	return o.plain.Read(p)
}
