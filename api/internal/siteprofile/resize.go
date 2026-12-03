package siteprofile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// A 2 MB file can claim enough pixels to use up the server's memory.
const maxPixels = 40_000_000

// ErrTooBig is a picture with more pixels than the server decodes.
var ErrTooBig = errors.New("siteprofile: the picture has too many pixels")

// Dimensions is the size of a picture as a browser shows it.
func Dimensions(raw []byte) (w, h int, err error) {
	_, w, h, _, err = header(raw)
	return w, h, err
}

// Resize makes an upright JPEG of the given width. A picture that is no wider comes back unchanged.
func Resize(raw []byte, width int) (out []byte, contentType string, w, h int, err error) {
	format, w, h, turn, err := header(raw)
	if err != nil {
		return nil, "", 0, 0, err
	}
	if w <= width {
		return raw, "image/" + format, w, h, nil
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, "", 0, 0, err
	}
	w, h = width, max(1, (h*width+w/2)/w)
	// scaled the way the file is stored, then turned, so only the small copy is turned
	sw, sh := w, h
	if turn >= 5 {
		sw, sh = h, w
	}
	scaled := image.NewRGBA(image.Rect(0, 0, sw, sh))
	draw.Draw(scaled, scaled.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(scaled, scaled.Bounds(), src, src.Bounds(), draw.Over, nil)
	upright := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			sx, sy := x, y
			switch turn {
			case 2:
				sx = sw - 1 - x
			case 3:
				sx, sy = sw-1-x, sh-1-y
			case 4:
				sy = sh - 1 - y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, sh-1-x
			case 7:
				sx, sy = sw-1-y, sh-1-x
			case 8:
				sx, sy = sw-1-y, x
			}
			upright.SetRGBA(x, y, scaled.RGBAAt(sx, sy))
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, upright, &jpeg.Options{Quality: 82}); err != nil {
		return nil, "", 0, 0, err
	}
	return buf.Bytes(), "image/jpeg", w, h, nil
}

// header reads the format, upright size and EXIF turn without decoding any pixel.
func header(raw []byte) (format string, w, h, turn int, err error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return "", 0, 0, 0, err
	}
	if int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return "", 0, 0, 0, ErrTooBig
	}
	w, h, turn = cfg.Width, cfg.Height, 1
	if format == "jpeg" {
		// shortcut: only JPEG turns are read, add WebP EXIF if phones start uploading turned WebP
		turn = orientation(raw)
	}
	if turn >= 5 {
		w, h = h, w
	}
	return format, w, h, turn, nil
}

// orientation is the EXIF turn of a JPEG, 1 to 8. The standard library does not read it.
func orientation(raw []byte) int {
	for i := 2; i+4 <= len(raw) && raw[i] == 0xFF && raw[i+1] != 0xDA; {
		end := i + 2 + int(binary.BigEndian.Uint16(raw[i+2:]))
		if end < i+4 || end > len(raw) {
			break
		}
		tiff, found := bytes.CutPrefix(raw[i+4:end], []byte("Exif\x00\x00"))
		if raw[i+1] != 0xE1 || !found || len(tiff) < 8 {
			i = end
			continue
		}
		var order binary.ByteOrder = binary.BigEndian
		if tiff[0] == 'I' {
			order = binary.LittleEndian
		}
		at := int64(order.Uint32(tiff[4:]))
		if at+2 > int64(len(tiff)) {
			break
		}
		for e, n := at+2, int(order.Uint16(tiff[at:])); n > 0 && e+12 <= int64(len(tiff)); e, n = e+12, n-1 {
			if order.Uint16(tiff[e:]) == 0x0112 {
				if v := int(order.Uint16(tiff[e+8:])); v >= 1 && v <= 8 {
					return v
				}
				return 1
			}
		}
		break
	}
	return 1
}

// Orientation is the EXIF turn of a JPEG, 1 to 8, or 1 when there is none.
func Orientation(raw []byte) int { return orientation(raw) }
