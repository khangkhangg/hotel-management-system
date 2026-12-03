package guestbooking

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"testing"

	"hotelpms/api/internal/siteprofile"
)

// jpegWith gives a small JPEG with an EXIF block (turn 6, a GPS pointer and a camera name), a comment and an IPTC block.
func jpegWith(t *testing.T) []byte {
	t.Helper()
	var plain bytes.Buffer
	if err := jpeg.Encode(&plain, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	le := binary.LittleEndian
	tiff := []byte("II*\x00\x08\x00\x00\x00")
	tiff = le.AppendUint16(tiff, 3)
	for _, e := range [][4]uint32{{0x0112, 3, 1, 6}, {0x8825, 4, 1, 60}, {0x010F, 2, 10, 50}} {
		tiff = le.AppendUint16(tiff, uint16(e[0]))
		tiff = le.AppendUint16(tiff, uint16(e[1]))
		tiff = le.AppendUint32(tiff, e[2])
		tiff = le.AppendUint32(tiff, e[3])
	}
	tiff = le.AppendUint32(tiff, 0)
	tiff = append(tiff, []byte("SECRETCAM\x00GPSLATLONG")...)
	seg := func(marker byte, body []byte) []byte {
		return append([]byte{0xFF, marker, byte((len(body) + 2) >> 8), byte(len(body) + 2)}, body...)
	}
	out := []byte{0xFF, 0xD8}
	out = append(out, seg(0xE1, append([]byte("Exif\x00\x00"), tiff...))...)
	out = append(out, seg(0xED, []byte("Photoshop 3.0\x00GPSIPTC"))...)
	out = append(out, seg(0xFE, []byte("GPSCOMMENT"))...)
	return append(out, plain.Bytes()[2:]...)
}

func TestIDPhotoLosesLocationAndKeepsItsTurn(t *testing.T) {
	in := jpegWith(t)
	if siteprofile.Orientation(in) != 6 || !bytes.Contains(in, []byte("GPS")) {
		t.Fatal("the test picture must start with a turn and location data")
	}
	out := stripJPEG(in)
	if bytes.Contains(out, []byte("GPS")) || bytes.Contains(out, []byte("SECRETCAM")) || bytes.Contains(out, []byte("Photoshop")) {
		t.Fatalf("location or camera data is left in the picture")
	}
	if got := siteprofile.Orientation(out); got != 6 {
		t.Fatalf("the turn must stay: got %d", got)
	}
	if _, err := jpeg.Decode(bytes.NewReader(out)); err != nil {
		t.Fatalf("the picture must still open: %v", err)
	}
	if png := []byte("\x89PNG\r\n\x1a\nxyz"); !bytes.Equal(stripJPEG(png), png) {
		t.Fatal("a png must pass through unchanged")
	}
}
