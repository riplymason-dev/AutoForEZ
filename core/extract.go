package core

import (
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
)

type pt struct{ x, y float64 }

// workSize — длинная сторона рабочей копии скана, на которой ищутся фото.
const workSize = 2400

// Quad — четыре угла фото в пикселях исходного скана (любой порядок).
type Quad [4][2]float64

// Detection — результат поиска фото на одном скане.
type Detection struct {
	Quads  []Quad
	BG     [3]int  // цвет фона листа
	K      float64 // масштаб рабочей копии
	Width  int
	Height int
}

// DefaultParams — настройки по умолчанию.
func DefaultParams() Params {
	return Params{Thresh: 40, MinArea: 0.8, Inset: 2, Quality: 95, Border: true, Split: true}
}

// Detect находит фото на скане.
func Detect(src *image.RGBA, P Params) Detection {
	r := detect(src, P)
	d := Detection{BG: r.bg, K: r.k, Width: src.Bounds().Dx(), Height: src.Bounds().Dy()}
	for _, rc := range r.rects {
		c := rc.corners()
		var q Quad
		for i := 0; i < 4; i++ {
			q[i] = [2]float64{c[i].x, c[i].y}
		}
		d.Quads = append(d.Quads, q)
	}
	return d
}

// Extract выпрямляет и вырезает одно фото, затем срезает остатки фона и белую рамку.
func Extract(src *image.RGBA, q Quad, d Detection, P Params) *image.RGBA {
	var c [4]pt
	for i := range c {
		c[i] = pt{q[i][0], q[i][1]}
	}
	o := orderPts(c)
	ctr := center(o)
	e := math.Max(1, math.Min(5, 1.5/d.K))
	for i, p := range o {
		dx, dy := p.x-ctr.x, p.y-ctr.y
		l := math.Hypot(dx, dy)
		if l > 0 {
			o[i] = pt{p.x + dx/l*e*1.41, p.y + dy/l*e*1.41}
		}
	}
	out := warp(src, o)
	return trimBands(out, d.BG, P.Border, int(P.Inset))
}

// IsImage — поддерживаемое расширение файла.
func IsImage(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".tif", ".tiff", ".bmp":
		return true
	}
	return false
}

// Load читает изображение в RGBA.
func Load(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	im, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть изображение: %v", err)
	}
	if r, ok := im.(*image.RGBA); ok && r.Rect.Min == (image.Point{}) {
		return r, nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, im.Bounds().Dx(), im.Bounds().Dy()))
	draw.Draw(dst, dst.Bounds(), im, im.Bounds().Min, draw.Src)
	return dst, nil
}

// Save сохраняет изображение (формат по расширению: jpg, png, tif).
func Save(img image.Image, path string, quality int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return png.Encode(f, img)
	case ".tif", ".tiff":
		return tiff.Encode(f, img, &tiff.Options{Compression: tiff.Deflate, Predictor: true})
	}
	return jpeg.Encode(f, img, &jpeg.Options{Quality: quality})
}

// Preview уменьшает изображение так, чтобы длинная сторона была не больше maxSide.
func Preview(src *image.RGBA, maxSide int) *image.RGBA {
	W, H := src.Bounds().Dx(), src.Bounds().Dy()
	k := float64(maxSide) / float64(maxi(W, H))
	if k >= 1 {
		return src
	}
	w, h := maxi(1, int(float64(W)*k)), maxi(1, int(float64(H)*k))
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	var wg sync.WaitGroup
	rows := make(chan int, h)
	for y := 0; y < h; y++ {
		rows <- y
	}
	close(rows)
	for i := 0; i < runtime.NumCPU(); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				y0, y1 := y*H/h, maxi(y*H/h+1, (y+1)*H/h)
				for x := 0; x < w; x++ {
					x0, x1 := x*W/w, maxi(x*W/w+1, (x+1)*W/w)
					var s [3]int
					n := 0
					for yy := y0; yy < y1; yy++ {
						o := yy*src.Stride + x0*4
						for xx := x0; xx < x1; xx++ {
							s[0] += int(src.Pix[o])
							s[1] += int(src.Pix[o+1])
							s[2] += int(src.Pix[o+2])
							o += 4
							n++
						}
					}
					d := y*out.Stride + x*4
					out.Pix[d], out.Pix[d+1], out.Pix[d+2], out.Pix[d+3] = uint8(s[0]/n), uint8(s[1]/n), uint8(s[2]/n), 255
				}
			}
		}()
	}
	wg.Wait()
	return out
}

func warp(src *image.RGBA, q [4]pt) *image.RGBA {
	tl, tr, br, bl := q[0], q[1], q[2], q[3]
	dist := func(a, b pt) float64 { return math.Hypot(a.x-b.x, a.y-b.y) }
	ow := maxi(1, int(math.Round(math.Max(dist(tl, tr), dist(bl, br)))))
	oh := maxi(1, int(math.Round(math.Max(dist(tl, bl), dist(tr, br)))))
	out := image.NewRGBA(image.Rect(0, 0, ow, oh))

	W, H := src.Bounds().Dx(), src.Bounds().Dy()
	sample := func(fx, fy float64, dst []uint8) {
		fx -= 0.5
		fy -= 0.5
		x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
		tx, ty := fx-float64(x0), fy-float64(y0)
		var acc [3]float64
		for j := 0; j < 2; j++ {
			for i := 0; i < 2; i++ {
				xx, yy := clampi(x0+i, 0, W-1), clampi(y0+j, 0, H-1)
				wgt := (1 - math.Abs(float64(i)-tx)) * (1 - math.Abs(float64(j)-ty))
				o := yy*src.Stride + xx*4
				acc[0] += wgt * float64(src.Pix[o])
				acc[1] += wgt * float64(src.Pix[o+1])
				acc[2] += wgt * float64(src.Pix[o+2])
			}
		}
		dst[0], dst[1], dst[2], dst[3] = uint8(acc[0]+0.5), uint8(acc[1]+0.5), uint8(acc[2]+0.5), 255
	}

	var wg sync.WaitGroup
	workers := runtime.NumCPU()
	rows := make(chan int, oh)
	for y := 0; y < oh; y++ {
		rows <- y
	}
	close(rows)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				v := (float64(y) + 0.5) / float64(oh)
				for x := 0; x < ow; x++ {
					u := (float64(x) + 0.5) / float64(ow)
					top := pt{tl.x + u*(tr.x-tl.x), tl.y + u*(tr.y-tl.y)}
					bot := pt{bl.x + u*(br.x-bl.x), bl.y + u*(br.y-bl.y)}
					sx, sy := top.x+v*(bot.x-top.x), top.y+v*(bot.y-top.y)
					o := y*out.Stride + x*4
					sample(sx, sy, out.Pix[o:o+4])
				}
			}
		}()
	}
	wg.Wait()
	return out
}

func trimBands(img *image.RGBA, bg [3]int, border bool, shave int) *image.RGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	bgMin := mini(bg[0], mini(bg[1], bg[2]))
	brightBg := bgMin >= 150

	paper := func(x, y int) bool { // пиксель цвета фона листа
		o := y*img.Stride + x*4
		for c := 0; c < 3; c++ {
			if absi(int(img.Pix[o+c])-bg[c]) > 16 {
				return false
			}
		}
		return true
	}
	white := func(x, y int) bool { // пиксель «пустой белый» (фон или белая рамка)
		o := y*img.Stride + x*4
		m := mini(int(img.Pix[o]), mini(int(img.Pix[o+1]), int(img.Pix[o+2])))
		return m >= bgMin-50
	}
	t, b, l, r := 0, h, 0, w
	run := func(isBlank func(x, y int) bool, maxFrac, need float64) {
		rowOK := func(y int) bool {
			n := 0
			for x := l; x < r; x++ {
				if isBlank(x, y) {
					n++
				}
			}
			return float64(n) >= need*float64(r-l)
		}
		colOK := func(x int) bool {
			n := 0
			for y := t; y < b; y++ {
				if isBlank(x, y) {
					n++
				}
			}
			return float64(n) >= need*float64(b-t)
		}
		mh, mw := int(maxFrac*float64(h)), int(maxFrac*float64(w))
		// если сторона начинается с тёмной полоски (тень у края скана), а сразу за ней
		// (в пределах 8 px) идёт однотонная полоса — перескакиваем через тень
		skip := func(ok func(i int) bool, start, step, limit int) int {
			if ok(start) {
				return start
			}
			for j := 1; j <= 8 && j < limit; j++ {
				if ok(start+j*step) && ok(start+(j+1)*step) && ok(start+(j+2)*step) {
					return start + j*step
				}
			}
			return start
		}
		for i := 0; i < 3; i++ { // повторяем: после среза стороны соседние выравниваются
			c0t, c0b, c0l, c0r := t, b, l, r
			if t+12 < b {
				t = skip(rowOK, t, 1, mh)
			}
			if b-12 > t {
				b = skip(func(i int) bool { return rowOK(i) }, b-1, -1, mh) + 1
			}
			if l+12 < r {
				l = skip(colOK, l, 1, mw)
			}
			if r-12 > l {
				r = skip(colOK, r-1, -1, mw) + 1
			}
			for t-c0t < mh && t < b-8 && rowOK(t) {
				t++
			}
			for c0b-b < mh && b-1 > t+8 && rowOK(b-1) {
				b--
			}
			for l-c0l < mw && l < r-8 && colOK(l) {
				l++
			}
			for c0r-r < mw && r-1 > l+8 && colOK(r-1) {
				r--
			}
			if t == c0t && b == c0b && l == c0l && r == c0r {
				break
			}
		}
	}
	run(paper, 0.15, 0.93)
	if border && brightBg {
		run(white, 0.12, 0.75) // рамка с пятнами/пылью: достаточно 75 % светлых пикселей
		// запас: срезаем ещё ~0.8 % размера, чтобы не осталось тонких светлых полос
		shave += int(math.Round(0.008 * float64(mini(w, h))))
	}
	t, b, l, r = t+shave, b-shave, l+shave, r-shave
	if r-l < 8 || b-t < 8 || (b-t)*2 < h || (r-l)*2 < w {
		return img
	}
	out := image.NewRGBA(image.Rect(0, 0, r-l, b-t))
	for y := t; y < b; y++ {
		copy(out.Pix[(y-t)*out.Stride:(y-t)*out.Stride+(r-l)*4], img.Pix[y*img.Stride+l*4:y*img.Stride+r*4])
	}
	return out
}
