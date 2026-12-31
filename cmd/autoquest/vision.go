//go:build windows

// Pixel matching against small reference crops taken from the projector at its
// default window size. Resizing the window or changing DPI needs new crops.
package main

import (
	"embed"
	"image"
	"image/draw"
	"image/png"
)

//go:embed templates/*.png
var templateFiles embed.FS

type frame = image.RGBA

const (
	pixelTolerance = 60
	missAllowance  = 0.12
)

type vision struct {
	accept, done, leave, turnIn, take *frame
}

func newVision() (*vision, error) {
	v := &vision{}
	for name, target := range map[string]**frame{
		"accept": &v.accept, "done": &v.done, "leave": &v.leave,
		"bubble_turnin": &v.turnIn, "bubble_take": &v.take,
	} {
		f, err := templateFiles.Open("templates/" + name + ".png")
		if err != nil {
			return nil, err
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			return nil, err
		}
		*target = toRGBA(img)
	}
	return v, nil
}

func toRGBA(src image.Image) *frame {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), src, b.Min, draw.Src)
	return out
}

func (v *vision) observe(shot *frame) observation {
	o := observation{
		accept: find(shot, v.accept),
		done:   find(shot, v.done),
		leave:  find(shot, v.leave),
		turnIn: find(shot, v.turnIn),
		take:   find(shot, v.take),
	}
	if o.leave != nil {
		o.dialogHasQuest = hasRed(shot, o.leave.add(point{-147, -186}))
	}
	o.tracker = findTrackerLink(shot)
	return o
}

func distance(a *frame, i int, b *frame, j int) int {
	return abs(int(a.Pix[i])-int(b.Pix[j])) +
		abs(int(a.Pix[i+1])-int(b.Pix[j+1])) +
		abs(int(a.Pix[i+2])-int(b.Pix[j+2]))
}

func find(shot, tpl *frame) *point {
	w, h := tpl.Rect.Dx(), tpl.Rect.Dy()
	allowed := int(float64(w*h/4) * missAllowance)
	for y := 0; y+h <= shot.Rect.Dy(); y++ {
		for x := 0; x+w <= shot.Rect.Dx(); x++ {
			if matches(shot, tpl, x, y, allowed) {
				return &point{x + w/2, y + h/2}
			}
		}
	}
	return nil
}

func matches(shot, tpl *frame, x, y, allowed int) bool {
	misses := 0
	for ty := 0; ty < tpl.Rect.Dy(); ty += 2 {
		for tx := 0; tx < tpl.Rect.Dx(); tx += 2 {
			if distance(shot, shot.PixOffset(x+tx, y+ty), tpl, tpl.PixOffset(tx, ty)) > pixelTolerance {
				misses++
				if misses > allowed {
					return false
				}
			}
		}
	}
	return true
}

func rgb(f *frame, x, y int) (int, int, int) {
	i := f.PixOffset(x, y)
	return int(f.Pix[i]), int(f.Pix[i+1]), int(f.Pix[i+2])
}

func hasRed(shot *frame, at point) bool {
	for y := at.y - 9; y <= at.y+9; y++ {
		for x := at.x - 8; x <= at.x+8; x++ {
			if !(image.Point{x, y}).In(shot.Rect) {
				continue
			}
			if r, g, b := rgb(shot, x, y); r > 190 && g < 80 && b < 80 {
				return true
			}
		}
	}
	return false
}

func findTrackerLink(shot *frame) *point {
	width, height := shot.Rect.Dx(), shot.Rect.Dy()
	left, right := width-365, width-125
	top, bottom := 282, min(400, height-3)
	for y := top; y < bottom; y++ {
		sum, count := 0, 0
		for band := y; band < y+6; band++ {
			for x := left; x < right; x++ {
				if isLinkPixel(shot, x, band) {
					sum += x
					count++
				}
			}
		}
		if count >= 40 && hasBullet(shot, width-362, y) {
			return &point{sum / count, y + 9}
		}
	}
	return nil
}

func isLinkPixel(shot *frame, x, y int) bool {
	r, g, b := rgb(shot, x, y)
	if r < 190 || g < 135 || g > 215 || b > 90 {
		return false
	}
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			if nr, ng, nb := rgb(shot, x+dx, y+dy); nr+ng+nb < 170 {
				return true
			}
		}
	}
	return false
}

func changedFraction(a, b *frame) float64 {
	if a.Rect != b.Rect {
		return 1
	}
	total, changed := 0, 0
	for y := 180; y < a.Rect.Dy()-380; y += 4 {
		for x := 200; x < a.Rect.Dx()-200; x += 4 {
			total++
			if distance(a, a.PixOffset(x, y), b, b.PixOffset(x, y)) > pixelTolerance {
				changed++
			}
		}
	}
	if total == 0 {
		return 1
	}
	return float64(changed) / float64(total)
}

func hasBullet(shot *frame, left, top int) bool {
	white := 0
	for y := top; y < top+18 && y < shot.Rect.Dy(); y++ {
		for x := left; x < left+50; x++ {
			if r, g, b := rgb(shot, x, y); r > 160 && g > 160 && b > 160 {
				white++
			}
		}
	}
	return white >= 20
}
