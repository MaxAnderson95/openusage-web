// genicon renders the app icons (ascending usage bars on a dark tile)
// into static/. Run from the repo root: go run ./cmd/genicon
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"strconv"
)

var (
	bg    = color.NRGBA{0x0b, 0x0e, 0x14, 0xff}
	green = color.NRGBA{0x3f, 0xb9, 0x50, 0xff}
	amber = color.NRGBA{0xd2, 0x99, 0x22, 0xff}
	red   = color.NRGBA{0xf8, 0x51, 0x49, 0xff}
)

func main() {
	for _, size := range []int{180, 512} {
		img := render(size)
		f, err := os.Create("static/icon-" + strconv.Itoa(size) + ".png")
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			log.Fatal(err)
		}
		f.Close()
		log.Printf("wrote static/icon-%d.png", size)
	}
}

func render(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	fill(img, img.Bounds(), bg)

	// three ascending rounded bars, centered
	barW := size / 6
	gap := size / 12
	totalW := 3*barW + 2*gap
	x := (size - totalW) / 2
	base := size * 3 / 4
	heights := []int{size / 4, size * 5 / 12, size * 7 / 12}
	cols := []color.NRGBA{green, amber, red}
	r := barW / 3
	for i, h := range heights {
		rect := image.Rect(x+i*(barW+gap), base-h, x+i*(barW+gap)+barW, base)
		fillRounded(img, rect, r, cols[i])
	}
	return img
}

func fill(img *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
}

// fillRounded fills a rect with semicircle-capped top corners (bar-chart look).
func fillRounded(img *image.NRGBA, r image.Rectangle, rad int, c color.NRGBA) {
	fr := float64(rad)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if y < r.Min.Y+rad { // rounded top corners
				var cx, cy float64
				if x < r.Min.X+rad {
					cx, cy = float64(r.Min.X+rad), float64(r.Min.Y+rad)
				} else if x >= r.Max.X-rad {
					cx, cy = float64(r.Max.X-rad-1), float64(r.Min.Y+rad)
				} else {
					img.SetNRGBA(x, y, c)
					continue
				}
				if math.Hypot(float64(x)-cx, float64(y)-cy) <= fr {
					img.SetNRGBA(x, y, c)
				}
			} else {
				img.SetNRGBA(x, y, c)
			}
		}
	}
}
