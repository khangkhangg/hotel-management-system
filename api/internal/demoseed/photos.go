package demoseed

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"image/png"
	"io/fs"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hotelpms/api/internal/db"
	"hotelpms/api/internal/ids"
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

// stock holds real pictures, which replace the drawn ones. See photos/README.txt for the names.
//
//go:embed all:photos
var embedded embed.FS
var stock fs.FS = embedded

// galleryCaptions are the captions that presentation gives the three drawn gallery pictures.
var galleryCaptions = map[string]string{"exterior": "Hotel Riverside on the Han River", "lobby": "The lobby", "restaurant": "Breakfast at the river restaurant"}

// finishSite gives the demo hotel what the owner's own hotel has: a logo, a phone and email, and any real pictures.
func finishSite(ctx context.Context, pool *pgxpool.Pool, org, property uuid.UUID) error {
	return db.WithOrg(ctx, pool, org, func(tx pgx.Tx) error {
		var logo bytes.Buffer
		if err := png.Encode(&logo, logoImage()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into property_photo (id, organization_id, property_id, kind, content_type, caption, data, width, height)
			values ($1, $2, $3, 'logo', 'image/png', '', $4, 256, 256)`, ids.New(), org, property, logo.Bytes()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update property set contact_phone = '+84 90 000 0001', contact_email = 'desk@riverside.invalid' where id = $1`, property); err != nil {
			return err
		}
		for _, k := range kinds {
			t := strings.ToLower(k.test)
			for n := 1; n <= 6; n++ {
				name := "room-" + t
				if n > 1 {
					name += fmt.Sprint("-", n)
				}
				data, w, h, ok := stockPhoto(name)
				if !ok {
					break
				}
				var typeID uuid.UUID
				if err := tx.QueryRow(ctx, `select id from room_type where property_id = $1 and name = $2`, property, k.name).Scan(&typeID); err != nil {
					return err
				}
				q := `insert into property_photo (id, organization_id, property_id, kind, content_type, caption, data, room_type_id, width, height, cover)
					values ($1, $2, $3, 'room', 'image/jpeg', $4, $5, $6, $7, $8, false)`
				if n == 1 { // the drawn cover is replaced, so the count stays the same
					if _, err := tx.Exec(ctx, `delete from property_photo where room_type_id = $1`, typeID); err != nil {
						return err
					}
					q = strings.Replace(q, "false)", "true)", 1)
				}
				if _, err := tx.Exec(ctx, q, ids.New(), org, property, k.name, data, typeID, w, h); err != nil {
					return err
				}
			}
		}
		for kind, caption := range galleryCaptions {
			if data, w, h, ok := stockPhoto("gallery-" + kind); ok {
				if _, err := tx.Exec(ctx, `update property_photo set data = $3, width = $4, height = $5 where property_id = $1 and kind = 'gallery' and caption = $2`, property, caption, data, w, h); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func stockPhoto(name string) (data []byte, w, h int, ok bool) {
	data, err := fs.ReadFile(stock, "photos/"+name+".jpg")
	if err != nil {
		return nil, 0, 0, false
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	return data, cfg.Width, cfg.Height, err == nil
}

// logoImage is a square in the brand colour with a white roof line.
func logoImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 256, 256))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{54, 98, 122, 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(56, 120, 200, 200), image.NewUniform(color.RGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(88, 72, 168, 120), image.NewUniform(color.RGBA{255, 255, 255, 255}), image.Point{}, draw.Src)
	return img
}
