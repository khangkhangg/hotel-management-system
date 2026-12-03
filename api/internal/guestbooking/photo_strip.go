package guestbooking

import (
	"encoding/binary"

	"hotelpms/api/internal/siteprofile"
)

// stripJPEG drops the location and camera data of a JPEG: the EXIF and XMP block, the IPTC block and comments all go.
// A new EXIF block keeps only the turn, so a phone photo is not shown sideways. Other data passes through unchanged.
// It returns nil when the headers are damaged, because the picture could not be checked. Anything that is not a JPEG comes back as it was.
func stripJPEG(b []byte) []byte {
	if len(b) < 2 || b[0] != 0xFF || b[1] != 0xD8 {
		return b
	}
	out := []byte{0xFF, 0xD8}
	if turn := siteprofile.Orientation(b); turn > 1 {
		// one entry: the turn, as a big-endian TIFF inside an EXIF block
		body := []byte("Exif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00")
		body[6+8+2+8+1] = byte(turn)
		out = append(out, 0xFF, 0xE1, 0, 0)
		binary.BigEndian.PutUint16(out[len(out)-2:], uint16(len(body)+2))
		out = append(out, body...)
	}
	i := 2
	for i+4 <= len(b) && b[i] == 0xFF {
		m := b[i+1]
		if m == 0xDA { // the picture data starts here
			break
		}
		n := int(binary.BigEndian.Uint16(b[i+2:])) + 2
		if n < 4 || i+n > len(b) {
			return nil
		}
		if m != 0xE1 && m != 0xED && m != 0xFE {
			out = append(out, b[i:i+n]...)
		}
		i += n
	}
	return append(out, b[i:]...)
}
