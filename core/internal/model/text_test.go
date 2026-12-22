package model_test

import (
	"testing"

	"github.com/IAMichan/atrium/core/internal/model"
)

func TestStripBidi(t *testing.T) {
	for in, want := range map[string]string{
		"photo\u202Egpj.exe":    "photogpj.exe",
		"a\u2066b\u2069c":       "abc",
		"x\u200Ey\u200Fz\u061C": "xyz",
		"plain العربية":         "plain العربية",
	} {
		if got := model.StripBidi(in); got != want {
			t.Errorf("StripBidi(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCleanFileName(t *testing.T) {
	for in, want := range map[string]string{
		"a\u202Eb.txt":  "ab.txt",
		"line\nbreak":   "line break",
		" \tspaced.txt": "spaced.txt",
		"x\u2028y":      "x y",
		"ok.jpg":        "ok.jpg",
	} {
		if got := model.CleanFileName(in); got != want {
			t.Errorf("CleanFileName(%q) = %q, want %q", in, got, want)
		}
	}
}
