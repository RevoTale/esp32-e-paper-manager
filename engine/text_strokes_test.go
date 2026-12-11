package engine

import (
	"fmt"
	"image"
	"testing"

	"github.com/RevoTale/esp32-e-paper-manager/display"
)

func TestSmallTextStrokesAndCounters(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for _, palette := range []struct {
		ink, paper string
		bit        display.Color
	}{
		{"#555", "#fff", display.Black},
		{"#ccc", "#222", display.White},
	} {
		// The selected 6x13 zero has one counter and its eight has two.
		for _, glyph := range []struct {
			text  string
			holes int
		}{{"0", 1}, {"8", 2}, {"3", 0}, {"О", 1}, {"Н", 0}} {
			t.Run(palette.ink+"/"+glyph.text, func(t *testing.T) {
				html := fmt.Sprintf(`<div style="width:20px;height:18px;line-height:16px;font-size:11px;text-align:center;color:%s;background:%s">%s</div>`, palette.ink, palette.paper, glyph.text)
				frame, err := r.Render(t.Context(), display.Size{Width: 20, Height: 18}, []byte(html))
				if err != nil {
					t.Fatal(err)
				}
				ink := countRegions(frame, palette.bit, true)
				paper := countRegions(frame, frame.Pixel(0, 0), false)
				if ink != 1 || paper != 1+glyph.holes {
					t.Errorf("got %d ink fragments and %d enclosed spaces, want one stroke group and %d enclosed spaces", ink, paper-1, glyph.holes)
				}
			})
		}
	}
}

func TestAdjacentTextAndDatePunctuationStaySeparate(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		text, css string
		groups    int
	}{
		{"11:11", "font-size:11px;color:#555", 6},
		{"ННН", "font-size:14px;color:#111;font-weight:bold", 3},
		{"ії", "font-size:16px;color:#111", 5},
	} {
		t.Run(tc.text, func(t *testing.T) {
			html := fmt.Sprintf(`<div style="padding-left:3.5px;%s">%s</div>`, tc.css, tc.text)
			frame, err := r.Render(t.Context(), display.Size{Width: 60, Height: 25}, []byte(html))
			if err != nil {
				t.Fatal(err)
			}
			if got := countRegions(frame, display.Black, true); got != tc.groups {
				t.Errorf("got %d ink groups, want %d", got, tc.groups)
			}
		})
	}
}

func TestGlyphCoveragePreservesCSSInkAlpha(t *testing.T) {
	img := rendered(t, 50, 25, `<div style="font-size:16px;background:white;color:rgba(0,0,0,0.25)">Тест</div>`)
	darkest := uint8(255)
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			darkest = min(darkest, img.RGBAAt(x, y).R)
		}
	}
	if darkest != 191 {
		t.Fatalf("darkest text pixel = %d, want 25%% black over white (191)", darkest)
	}
}

// Diagonally touching ink forms a stroke. Background uses edge neighbors so
// that a diagonal stroke still encloses the inside of a letter or digit.
func countRegions(frame display.Frame, ink display.Color, diagonals bool) int {
	steps := []image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	if diagonals {
		steps = append(steps, image.Pt(1, 1), image.Pt(1, -1), image.Pt(-1, 1), image.Pt(-1, -1))
	}
	bounds := image.Rect(0, 0, frame.Size().Width, frame.Size().Height)
	seen := map[image.Point]bool{}
	regions := 0
	for y := range bounds.Dy() {
		for x := range bounds.Dx() {
			start := image.Pt(x, y)
			if seen[start] || frame.Pixel(x, y) != ink {
				continue
			}
			regions++
			markRegion(frame, bounds, start, ink, steps, seen)
		}
	}
	return regions
}

func markRegion(frame display.Frame, bounds image.Rectangle, start image.Point, ink display.Color, steps []image.Point, seen map[image.Point]bool) {
	seen[start] = true
	queue := []image.Point{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, step := range steps {
			n := p.Add(step)
			if n.In(bounds) && !seen[n] && frame.Pixel(n.X, n.Y) == ink {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
}
