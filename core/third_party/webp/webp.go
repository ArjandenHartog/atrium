// Package webp is a CGO-free stand-in for go.mau.fi/webp, wired in with a
// replace directive. The connectors only use Encode, which is implemented
// here with libwebp compiled to WebAssembly.
package webp

import (
	"image"
	"io"

	"github.com/gen2brain/webp"
)

// Options mirrors go.mau.fi/webp.Options.
type Options struct {
	Lossless bool
	Quality  float32 // 0 ~ 100
	Exact    bool
}

// Encode writes m as WebP. A nil opt uses quality 90, like the original.
func Encode(w io.Writer, m image.Image, opt *Options) error {
	o := webp.Options{Quality: 90, Method: webp.DefaultMethod}
	if opt != nil {
		o.Lossless, o.Quality, o.Exact = opt.Lossless, int(opt.Quality), opt.Exact
	}
	return webp.Encode(w, m, o)
}
