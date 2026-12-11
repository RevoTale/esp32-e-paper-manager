package engine

import (
	"unicode"

	"github.com/tdewolff/canvas"
	canvastext "github.com/tdewolff/canvas/text"
)

// Use the same face for intrinsic measurements, wrapping, ellipsis and paint.
// Choose it from the original text, before layout inserts breaks or trims runs.
func (f fonts) elementFace(e *element) *canvas.FontFace {
	if e.textFace == nil {
		if f.usePixelFace(e) {
			e.textFace = f.pixel.Face(13*72/25.4, e.css.Color("color"))
		} else {
			e.textFace = f.face(e.css)
		}
		if e.direction == "rtl" {
			e.textFace.Direction = canvastext.RightToLeft
		}
	}
	return e.textFace
}

func (f fonts) usePixelFace(e *element) bool {
	size := e.css.FontSize()
	if size < 11 || size > 13 || e.direction == "rtl" || e.css.Keyword("font-weight") == "bold" || e.css.Keyword("font-style") == "italic" {
		return false
	}
	for _, child := range e.node.Children {
		for _, r := range child.Text {
			if !f.pixelRune(r) {
				return false
			}
		}
	}
	return true
}

func (f fonts) pixelRune(r rune) bool {
	if cssSpace(r) {
		return true
	}
	// A bitmap strike has no contextual shaping or mark anchors. Keep the
	// original face for a whole text owner that needs them or a missing glyph.
	return unicode.In(r, unicode.Latin, unicode.Cyrillic, unicode.Greek, unicode.Common) &&
		!unicode.IsMark(r) && !unicode.Is(unicode.Cf, r) && f.pixel.GlyphIndex(r) != 0
}
