package demoseed

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
)

// scene draws a simple picture of a place: a wall and floor in two colors, a window with the sky or the river, and what the kind
// adds (a bed, a table and chairs, a building). The hotel has no photographs of its own, so the demo draws them.
func scene(kind string, wall, floor, accent color.RGBA) []byte {
	const w, h = 960, 640
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	gradient(img, image.Rect(0, 0, w, h*2/3), shade(wall, 1.12), shade(wall, 0.9))
	gradient(img, image.Rect(0, h*2/3, w, h), shade(floor, 1.05), shade(floor, 0.8))
	box := func(x0, y0, x1, y1 int, c color.RGBA) {
		draw.Draw(img, image.Rect(x0, y0, x1, y1), image.NewUniform(c), image.Point{}, draw.Src)
	}
	switch kind {
	case "exterior":
		gradient(img, image.Rect(0, 0, w, h*2/3), color.RGBA{250, 214, 160, 255}, color.RGBA{120, 170, 215, 255})
		gradient(img, image.Rect(0, h*2/3, w, h), color.RGBA{40, 110, 150, 255}, color.RGBA{20, 70, 110, 255}) // the river
		box(220, 130, 740, h*2/3, wall)
		for r := 0; r < 5; r++ {
			for c := 0; c < 9; c++ {
				box(250+c*55, 160+r*68, 285+c*55, 205+r*68, shade(accent, 0.9+0.04*float64((r+c)%3)))
			}
		}
		box(200, 110, 760, 130, accent)
	case "lobby", "restaurant":
		box(120, 250, 840, 262, accent)
		for i := 0; i < 5; i++ {
			x := 140 + i*140
			box(x, 380, x+90, 392, shade(accent, 0.7))
			box(x+8, 392, x+16, 480, shade(accent, 0.5))
			box(x+74, 392, x+82, 480, shade(accent, 0.5))
		}
		for i := 0; i < 4; i++ {
			box(190+i*170, 90, 200+i*170, 230, color.RGBA{255, 244, 200, 255}) // hanging lights
		}
	default: // a room
		gradient(img, image.Rect(620, 110, 880, 330), color.RGBA{190, 225, 245, 255}, color.RGBA{110, 165, 205, 255})
		box(615, 105, 885, 112, accent)
		box(615, 328, 885, 336, accent)
		box(748, 110, 752, 330, accent)
		bw := 440
		if kind == "suite" {
			bw = 520
		}
		box(110, 330, 110+bw, 470, shade(accent, 0.75)) // the bed
		box(110, 270, 110+bw, 335, shade(accent, 0.55)) // its headboard
		box(130, 330, 130+bw-20, 400, color.RGBA{245, 243, 238, 255})
		box(140, 336, 140+bw/2-30, 372, color.RGBA{255, 255, 255, 255}) // pillows
		box(150+bw/2, 336, 140+bw-30, 372, color.RGBA{255, 255, 255, 255})
		box(75, 380, 105, 470, shade(wall, 0.7)) // a table
		box(80, 330, 100, 380, color.RGBA{255, 226, 150, 255})
		if kind == "suite" {
			box(700, 430, 880, 500, shade(accent, 0.6)) // a sofa
			box(700, 400, 880, 440, shade(accent, 0.45))
		}
	}
	var out bytes.Buffer
	_ = jpeg.Encode(&out, img, &jpeg.Options{Quality: 80})
	return out.Bytes()
}

func shade(c color.RGBA, f float64) color.RGBA {
	m := func(v uint8) uint8 { return uint8(min(255, float64(v)*f)) }
	return color.RGBA{m(c.R), m(c.G), m(c.B), 255}
}

func gradient(img *image.RGBA, r image.Rectangle, top, bottom color.RGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		t := float64(y-r.Min.Y) / float64(max(1, r.Dy()-1))
		mix := func(a, b uint8) uint8 { return uint8(float64(a)*(1-t) + float64(b)*t) }
		draw.Draw(img, image.Rect(r.Min.X, y, r.Max.X, y+1), image.NewUniform(color.RGBA{mix(top.R, bottom.R), mix(top.G, bottom.G), mix(top.B, bottom.B), 255}), image.Point{}, draw.Src)
	}
}
