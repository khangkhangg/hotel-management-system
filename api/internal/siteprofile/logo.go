package siteprofile

import (
	"bytes"
	"errors"
	"image"
	"image/png"

	"golang.org/x/image/draw"
)

// maxLogoSide is the longest side a stored logo keeps, in pixels. A bigger one is scaled down.
const maxLogoSide = 512

// minLogoSide is the shortest allowed longer side: a smaller picture is unreadable once shown.
const minLogoSide = 64

var ErrLogoTooSmall = errors.New("siteprofile: the logo is under 64 pixels")

// ShrinkLogo returns the logo as a PNG whose longer side is at most maxLogoSide, with the aspect
// ratio and any transparency kept. A picture already that small comes back unchanged.
// shortcut: SVG is refused (it can carry script), so a vector logo must be exported as PNG first.
func ShrinkLogo(raw []byte) (out []byte, w, h int, err error) {
	_, w, h, _, err = header(raw)
	if err != nil {
		return nil, 0, 0, err
	}
	if max(w, h) < minLogoSide {
		return nil, 0, 0, ErrLogoTooSmall
	}
	if max(w, h) <= maxLogoSide {
		return raw, w, h, nil
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, 0, 0, err
	}
	if w >= h {
		w, h = maxLogoSide, max(1, (h*maxLogoSide+w/2)/w)
	} else {
		w, h = max(1, (w*maxLogoSide+h/2)/h), maxLogoSide
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, 0, 0, err
	}
	return buf.Bytes(), w, h, nil
}
