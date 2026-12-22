package demo

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/IAMichan/atrium/core/internal/model"
)

// voiceNote makes a short hummed melody as a voice message.
func (s *Sim) voiceNote(ctx context.Context) ([]model.Attachment, error) {
	const rate, seconds, bars = 16000, 9, 48
	notes := []float64{196, 220, 247, 220, 294, 262, 247, 220, 196}
	pcm := make([]int16, rate*seconds)
	phase := 0.0
	for i := range pcm {
		t := float64(i) / rate
		n := math.Mod(t, 1)
		phase += 2 * math.Pi * notes[int(t)] * (1 + 0.004*math.Sin(2*math.Pi*5*t)) / rate
		level := math.Min(1, n*12) * math.Exp(-1.6*n) * (0.7 + 0.3*math.Sin(2*math.Pi*3.1*t))
		pcm[i] = int16(9000 * level * (math.Sin(phase) + 0.35*math.Sin(2*phase) + 0.12*math.Sin(3*phase)))
	}
	wave := make([]int, bars)
	for i, v := range pcm {
		b := i * bars / len(pcm)
		wave[b] = max(wave[b], int(math.Abs(float64(v)))/12)
	}
	var buf bytes.Buffer
	size := uint32(len(pcm) * 2)
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, 36+size)
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, struct {
		Len          uint32
		Format, Chan uint16
		Rate, Bytes  uint32
		Align, Bits  uint16
	}{16, 1, 1, rate, rate * 2, 2, 16})
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, size)
	_ = binary.Write(&buf, binary.LittleEndian, pcm)
	total := int64(buf.Len())
	id, err := s.keep(ctx, &buf, "audio/wav", "Voice message.wav")
	return []model.Attachment{{
		ID: id, Kind: "audio", Mime: "audio/wav", Name: "Voice message.wav", Size: total,
		DurationMS: seconds * 1000, Voice: true, Waveform: wave,
	}}, err
}

// document makes a one-page PDF.
func (s *Sim) document(ctx context.Context, name, title string) ([]model.Attachment, error) {
	text := fmt.Sprintf("BT /F1 24 Tf 72 740 Td (%s) Tj 0 -40 Td /F1 12 Tf (This is a sample document from the Atrium demo.) Tj ET", title)
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(text), text),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	var at []int
	for i, o := range objects {
		at = append(at, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	start := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, o := range at {
		fmt.Fprintf(&buf, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, start)
	size := int64(buf.Len())
	id, err := s.keep(ctx, &buf, "application/pdf", name)
	return []model.Attachment{{ID: id, Kind: "file", Mime: "application/pdf", Name: name, Size: size}}, err
}
