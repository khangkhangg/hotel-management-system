package siteprofile_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	pngenc "image/png"
	"testing"

	"hotelpms/api/internal/siteprofile"
)

var red = color.NRGBA{R: 255, A: 255}

// marked is a blue picture whose top left quarter is red.
func marked(w, h int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(m, m.Bounds(), image.NewUniform(color.NRGBA{B: 255, A: 255}), image.Point{}, draw.Src)
	draw.Draw(m, image.Rect(0, 0, w/2, h/2), image.NewUniform(red), image.Point{}, draw.Src)
	return m
}

func jpegOf(t *testing.T, m image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, m, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func pngOf(t *testing.T, m image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := pngenc.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// turned adds the EXIF rotation tag a phone writes.
func turned(raw []byte, orientation byte) []byte {
	exif := []byte("Exif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00")
	exif[6+8+2+8+1] = orientation
	out := append([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0, byte(len(exif) + 2)}, exif...)
	return append(out, raw[2:]...)
}

// webpSolid is a lossless WebP of one colour. Go has no WebP encoder.
func webpSolid(w, h int, r, g, b byte) []byte {
	var bits []byte
	n := 0
	put := func(v, count int) {
		for i := 0; i < count; i++ {
			if n%8 == 0 {
				bits = append(bits, 0)
			}
			bits[n/8] |= byte(v>>i&1) << (n % 8)
			n++
		}
	}
	put(0x2f, 8)
	put(w-1, 14)
	put(h-1, 14)
	put(0, 4) // no alpha, version 0
	put(0, 3) // no transform, colour cache or meta codes
	for _, symbol := range []byte{g, r, b, 255, 0} {
		put(1, 1) // simple code
		put(0, 1) // one symbol
		put(1, 1) // 8 bits long
		put(int(symbol), 8)
	}
	if len(bits)%2 == 1 {
		bits = append(bits, 0)
	}
	out := []byte("RIFF\x00\x00\x00\x00WEBPVP8L\x00\x00\x00\x00")
	binary.LittleEndian.PutUint32(out[4:], uint32(12+len(bits)))
	binary.LittleEndian.PutUint32(out[16:], uint32(len(bits)))
	return append(out, bits...)
}

// pngClaiming is a few bytes whose header promises a huge picture.
func pngClaiming(w, h uint32) []byte {
	chunk := binary.BigEndian.AppendUint32([]byte("IHDR"), w)
	chunk = append(binary.BigEndian.AppendUint32(chunk, h), 8, 2, 0, 0, 0)
	out := append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0d"), chunk...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(chunk))
}

func resized(t *testing.T, raw []byte, width, wantW, wantH int) image.Image {
	t.Helper()
	out, ctype, w, h, err := siteprofile.Resize(raw, width)
	if err != nil {
		t.Fatal(err)
	}
	if ctype != "image/jpeg" || w != wantW || h != wantH {
		t.Fatalf("got %s %dx%d, want image/jpeg %dx%d", ctype, w, h, wantW, wantH)
	}
	m, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if m.Bounds().Dx() != wantW || m.Bounds().Dy() != wantH {
		t.Fatalf("the file is %v, want %dx%d", m.Bounds(), wantW, wantH)
	}
	return m
}

func near(c color.Color, r, g, b int) bool {
	cr, cg, cb, _ := c.RGBA()
	off := func(a uint32, want int) bool { d := int(a>>8) - want; return d < -12 || d > 12 }
	return !off(cr, r) && !off(cg, g) && !off(cb, b)
}

func TestAWideJPEGIsScaledDown(t *testing.T) {
	resized(t, jpegOf(t, marked(2000, 1000)), 800, 800, 400)
}

func TestEveryEXIFOrientationComesOutUpright(t *testing.T) {
	source := jpegOf(t, marked(2000, 1000))
	// where the stored top left corner ends up, as halves of the upright picture
	corners := [9][2]int{1: {0, 0}, 2: {1, 0}, 3: {1, 1}, 4: {0, 1}, 5: {0, 0}, 6: {1, 0}, 7: {1, 1}, 8: {0, 1}}
	for o := 1; o <= 8; o++ {
		w, h, fullW, fullH := 400, 200, 2000, 1000
		if o >= 5 {
			h, fullW, fullH = 800, 1000, 2000
		}
		raw := turned(source, byte(o))
		m := resized(t, raw, 400, w, h)
		for x := 0; x < 2; x++ {
			for y := 0; y < 2; y++ {
				isRed := near(m.At(w/4+x*w/2, h/4+y*h/2), 255, 0, 0)
				if isRed != (corners[o] == [2]int{x, y}) {
					t.Errorf("orientation %d: quarter %d,%d red is %v", o, x, y, isRed)
				}
			}
		}
		if gw, gh, err := siteprofile.Dimensions(raw); err != nil || gw != fullW || gh != fullH {
			t.Errorf("orientation %d: dimensions %dx%d %v", o, gw, gh, err)
		}
	}
}

func TestATransparentPNGTurnsWhite(t *testing.T) {
	m := resized(t, pngOf(t, image.NewNRGBA(image.Rect(0, 0, 900, 600))), 400, 400, 267)
	if !near(m.At(200, 133), 255, 255, 255) {
		t.Fatalf("got %v", m.At(200, 133))
	}
}

func TestAWebPDecodes(t *testing.T) {
	m := resized(t, webpSolid(1200, 600, 20, 160, 80), 400, 400, 200)
	if !near(m.At(200, 100), 20, 160, 80) {
		t.Fatalf("got %v", m.At(200, 100))
	}
}

func TestAPictureNoWiderThanAskedIsUnchanged(t *testing.T) {
	raw := pngOf(t, marked(300, 200))
	out, ctype, w, h, err := siteprofile.Resize(raw, 400)
	if err != nil || !bytes.Equal(out, raw) || ctype != "image/png" || w != 300 || h != 200 {
		t.Fatalf("%s %dx%d %v", ctype, w, h, err)
	}
}

func TestAHugePictureIsRefusedFromItsHeader(t *testing.T) {
	raw := pngClaiming(20000, 20000) // no pixel data at all, so only the header can have been read
	if _, _, _, _, err := siteprofile.Resize(raw, 400); !errors.Is(err, siteprofile.ErrTooBig) {
		t.Fatalf("resize: %v", err)
	}
	if _, _, err := siteprofile.Dimensions(raw); !errors.Is(err, siteprofile.ErrTooBig) {
		t.Fatalf("dimensions: %v", err)
	}
}

func TestATruncatedPictureIsAnError(t *testing.T) {
	raw := jpegOf(t, marked(2000, 1000))
	for _, bad := range [][]byte{raw[:len(raw)/2], raw[:10], turned(raw, 6)[:14], nil} {
		if _, _, _, _, err := siteprofile.Resize(bad, 400); err == nil {
			t.Errorf("%d bytes resized", len(bad))
		}
	}
}
