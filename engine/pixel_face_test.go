package engine

import (
	"bytes"
	"image/png"
	"os"
	"testing"

	"github.com/RevoTale/esp32-e-paper-manager/display"
)

// The oracle was drawn from the original 6x13.bdf bit rows, independently of
// the converted TrueType file, the shaping engine and the monochrome packer.
func TestSmallLabelsMatchApprovedBitmap(t *testing.T) {
	const html = `<div style="padding-left:4px;padding-top:3px;font-size:13px;line-height:18px;height:18px;color:#555">08:58 · 88 · В З Z Y Ÿ Її</div>
<div style="padding-left:4px;font-size:13px;line-height:18px;height:18px;color:#111">Вісім зустрічей · Її дії</div>`
	data, err := os.ReadFile("testdata/fixed-6x13.png")
	if err != nil {
		t.Fatal(err)
	}
	want, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	size := display.Size{Width: want.Bounds().Dx(), Height: want.Bounds().Dy()}
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	frame, err := r.Render(t.Context(), size, []byte(html))
	if err != nil {
		t.Fatal(err)
	}
	for y := range size.Height {
		for x := range size.Width {
			shade, _, _, _ := want.At(x, y).RGBA()
			if (frame.Pixel(x, y) == display.Black) != (shade == 0) {
				t.Fatalf("pixel (%d,%d) differs from the original bitmap", x, y)
			}
		}
	}
}

func TestSmallFaceSelectionPreservesLayoutAndFallback(t *testing.T) {
	for _, tc := range []struct {
		style, attrs, text string
		pixel              bool
	}{
		{"font-size:11px", "", "08:58", true},
		{"font-size:12.5px;font-family:monospace", "", "Її дії", true},
		{"font-size:13px", "", "88", true},
		{"font-size:10px", "", "tiny", false},
		{"font-size:14px", "", "Title", false},
		{"font-size:12px;font-weight:bold", "", "Bold", false},
		{"font-size:12px;font-style:italic", "", "Italic", false},
		{"font-size:12px", `dir="rtl"`, "08:58", false},
		{"font-size:12px", "", "Cafe\u0301", false},
		{"font-size:12px", "", "abc אב", false},
		{"font-size:12px", "", "A\u200dB", false},
		{"font-size:12px", "", "☀🌙", false},
	} {
		s := layoutDocument(t, display.Size{Width: 160, Height: 36}, `<span id="s" `+tc.attrs+` style="`+tc.style+`">`+tc.text+`</span>`)
		e := elementID(s, "s")
		if got := e.textFace.Font == s.fonts.pixel; got != tc.pixel {
			t.Errorf("%q %s %s: pixel face=%v, want %v", tc.text, tc.style, tc.attrs, got, tc.pixel)
		}
		if tc.pixel && (len(e.fragments) != 1 || e.fragments[0].Width != float64(6*len([]rune(tc.text)))) {
			t.Errorf("%q: wrong measured width: %+v", tc.text, e.fragments)
		}
	}
}

func TestSmallLabelWrapAndFractionalPosition(t *testing.T) {
	s := layoutDocument(t, display.Size{Width: 80, Height: 50}, `<div id="wrap" style="font-size:11px;line-height:15px;width:20px">08 58</div>`)
	if got := elementID(s, "wrap").box.ContentHeight; got != 30 {
		t.Fatalf("two six-pixel digit pairs in 20px should wrap onto two lines, height %g", got)
	}
	base := rendered(t, 80, 40, `<div style="font-size:13px;line-height:18px">88 Її</div>`)
	shifted := rendered(t, 80, 40, `<div style="position:relative;left:2.75px;top:1px;font-size:13px;line-height:18px">88 Її</div>`)
	for y := 0; y < 18; y++ {
		for x := 0; x < 35; x++ {
			if shifted.RGBAAt(x+3, y+1) != base.RGBAAt(x, y) {
				t.Fatalf("fractional position changed glyph at %d,%d", x, y)
			}
		}
	}
}

func TestPixelFontEmergencyBreaksHaveNoInkOrAdvance(t *testing.T) {
	const style = "font-size:12px;line-height:16px;width:18px"
	got := rendered(t, 32, 50, `<div style="`+style+`;overflow-wrap:anywhere">123456789</div>`)
	want := rendered(t, 32, 50, `<div style="`+style+`">123<br>456<br>789</div>`)
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("soft breaks changed digit spacing or added visible ink")
	}
}
