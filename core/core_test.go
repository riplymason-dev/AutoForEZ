package core

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func fill(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	draw.Draw(img, r, &image.Uniform{c}, image.Point{}, draw.Src)
}

// Лист А4 (150 dpi) с тремя «фото»: два рядом с зазором 6 px и одно ниже.
func TestDetectSeparatesCloseRects(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1240, 1754))
	fill(img, img.Bounds(), color.RGBA{250, 250, 250, 255})
	fill(img, image.Rect(100, 100, 600, 500), color.RGBA{120, 60, 40, 255})
	fill(img, image.Rect(606, 100, 1100, 500), color.RGBA{40, 90, 130, 255})
	fill(img, image.Rect(200, 800, 1000, 1300), color.RGBA{60, 60, 60, 255})
	d := Detect(img, DefaultParams())
	if len(d.Quads) != 3 {
		t.Fatalf("ожидалось 3 фото, найдено %d", len(d.Quads))
	}
}

func TestExtractSize(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1240, 1754))
	fill(img, img.Bounds(), color.RGBA{250, 250, 250, 255})
	fill(img, image.Rect(300, 300, 900, 800), color.RGBA{30, 120, 60, 255})
	P := DefaultParams()
	d := Detect(img, P)
	if len(d.Quads) != 1 {
		t.Fatalf("ожидалось 1 фото, найдено %d", len(d.Quads))
	}
	out := Extract(img, d.Quads[0], d, P)
	w, h := out.Bounds().Dx(), out.Bounds().Dy()
	if w < 560 || w > 600 || h < 460 || h > 500 {
		t.Fatalf("неожиданный размер %dx%d", w, h)
	}
}
