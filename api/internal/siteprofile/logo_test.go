package siteprofile

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func pngOf(w, h int) []byte {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	m.Set(0, 0, color.NRGBA{R: 200, A: 255}) // the rest stays transparent
	var b bytes.Buffer
	_ = png.Encode(&b, m)
	return b.Bytes()
}

func TestShrinkLogoKeepsAspectAndTransparency(t *testing.T) {
	for _, c := range []struct{ w, h, wantW, wantH int }{
		{2000, 500, 512, 128}, // wide
		{400, 1600, 128, 512}, // tall
		{1024, 1024, 512, 512},
		{200, 100, 200, 100}, // already small: untouched
		{64, 64, 64, 64},
	} {
		out, w, h, err := ShrinkLogo(pngOf(c.w, c.h))
		if err != nil || w != c.wantW || h != c.wantH {
			t.Fatalf("%dx%d: got %dx%d err %v", c.w, c.h, w, h, err)
		}
		m, err := png.Decode(bytes.NewReader(out))
		if err != nil || m.Bounds().Dx() != w || m.Bounds().Dy() != h {
			t.Fatalf("%dx%d: output is not a %dx%d PNG: %v", c.w, c.h, w, h, err)
		}
		if _, _, _, a := m.At(w-1, h-1).RGBA(); a != 0 {
			t.Fatalf("%dx%d: transparency lost", c.w, c.h)
		}
	}
}

func TestShrinkLogoRefusesAPictureUnder64Pixels(t *testing.T) {
	if _, _, _, err := ShrinkLogo(pngOf(63, 40)); !errors.Is(err, ErrLogoTooSmall) {
		t.Fatalf("63x40: %v", err)
	}
	if _, _, _, err := ShrinkLogo(pngOf(64, 10)); err != nil { // the longer side counts
		t.Fatalf("64x10: %v", err)
	}
}

func TestShrinkLogoRefusesWhatIsNotAPicture(t *testing.T) {
	if _, _, _, err := ShrinkLogo([]byte("<svg onload=alert(1)/>")); err == nil {
		t.Fatal("svg text accepted")
	}
}
