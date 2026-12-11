package engine

import (
	"image"

	"github.com/srwiley/scanx"
	"github.com/tdewolff/canvas"
)

// Glyphs are solid CSS ink. Adjust geometric coverage before the scanner
// applies ink color and alpha, so light lettering benefits on a dark backdrop too.
func rasterizeGlyph(tile *image.RGBA, path *canvas.Path, style canvas.Style, view canvas.Matrix) {
	size := tile.Bounds().Size()
	spans := glyphSpans{scanx.NewImgSpanner(tile)}
	scanner := scanx.NewScanner(spans, size.X, size.Y)
	scanner.SetWinding(style.FillRule == canvas.NonZero)
	scanner.SetColor(style.Fill.Color)
	path.Copy().Transform(view).ToScanxScanner(scanner, float64(size.Y), canvas.DPMM(1))
	scanner.Draw()
}

type glyphSpans struct{ *scanx.ImgSpanner }

func (s glyphSpans) GetSpanFunc() scanx.SpanFunc {
	paint := s.ImgSpanner.GetSpanFunc()
	return func(y, x0, x1 int, coverage uint32) {
		// Leave a narrow antialiased edge between 3/16 and 7/16 coverage.
		const full = 0xffff
		ink := min(full, max(int(coverage)-0x3000, 0)*4)
		paint(y, x0, x1, uint32(ink))
	}
}
