package core

import (
	"image"
	"math"
	"sort"
)

// rectT — прямоугольник в повёрнутой системе координат:
// u-ось (ux,uy), v-ось перпендикулярна. Границы по u и v.
type rectT struct {
	ux, uy, minU, maxU, minV, maxV float64
}

func (r rectT) area() float64 { return (r.maxU - r.minU) * (r.maxV - r.minV) }

func (r rectT) corners() [4]pt {
	vx, vy := -r.uy, r.ux
	f := func(u, v float64) pt { return pt{u*r.ux + v*vx, u*r.uy + v*vy} }
	return [4]pt{f(r.minU, r.minV), f(r.maxU, r.minV), f(r.maxU, r.maxV), f(r.minU, r.maxV)}
}

func (r rectT) contains(p pt, slack float64) bool {
	vx, vy := -r.uy, r.ux
	u := p.x*r.ux + p.y*r.uy
	v := p.x*vx + p.y*vy
	return u >= r.minU-slack && u <= r.maxU+slack && v >= r.minV-slack && v <= r.maxV+slack
}

func (r rectT) scaled(k float64) rectT {
	return rectT{r.ux, r.uy, r.minU * k, r.maxU * k, r.minV * k, r.maxV * k}
}

// ---------- прямоугольник по набору пикселей ----------

func minAreaRectP(hull []pt) rectT {
	best := math.MaxFloat64
	var res rectT
	n := len(hull)
	for i := 0; i < n; i++ {
		a, b := hull[i], hull[(i+1)%n]
		dx, dy := b.x-a.x, b.y-a.y
		l := math.Hypot(dx, dy)
		if l == 0 {
			continue
		}
		ux, uy := dx/l, dy/l
		vx, vy := -uy, ux
		minU, maxU, minV, maxV := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for _, p := range hull {
			u := p.x*ux + p.y*uy
			v := p.x*vx + p.y*vy
			minU, maxU = math.Min(minU, u), math.Max(maxU, u)
			minV, maxV = math.Min(minV, v), math.Max(maxV, v)
		}
		area := (maxU - minU) * (maxV - minV)
		if area < best {
			best = area
			res = rectT{ux, uy, minU, maxU, minV, maxV}
		}
	}
	return res
}

// fitRect: минимальный прямоугольник по пикселям области + подтяжка сторон,
// если вдоль стороны покрытие маской < 50 % (убирает «хвосты» и пыль).
func fitRect(pix []int32, sw int) (rectT, float64) {
	if len(pix) == 0 {
		return rectT{ux: 1}, 0
	}
	ymin, ymax := math.MaxInt32, -1
	for _, p := range pix {
		y := int(p) / sw
		if y < ymin {
			ymin = y
		}
		if y > ymax {
			ymax = y
		}
	}
	lo := make([]int, ymax-ymin+1)
	hi := make([]int, ymax-ymin+1)
	for i := range lo {
		lo[i], hi[i] = math.MaxInt32, -1
	}
	for _, p := range pix {
		x, y := int(p)%sw, int(p)/sw-ymin
		if x < lo[y] {
			lo[y] = x
		}
		if x > hi[y] {
			hi[y] = x
		}
	}
	var pts []pt
	for i := range lo {
		if hi[i] >= 0 {
			y := float64(i+ymin) + 0.5
			pts = append(pts, pt{float64(lo[i]), y}, pt{float64(hi[i]) + 1, y})
		}
	}
	r := minAreaRectP(convexHull(pts))

	// подтяжка по гистограммам (только для почти прямоугольных областей)
	if float64(len(pix)) < 0.9*r.area() {
		return r, float64(len(pix)) / r.area()
	}
	vx, vy := -r.uy, r.ux
	lenU, lenV := r.maxU-r.minU, r.maxV-r.minV
	nu, nv := int(math.Ceil(lenU))+1, int(math.Ceil(lenV))+1
	hu, hv := make([]int32, nu), make([]int32, nv)
	for _, p := range pix {
		fx, fy := float64(int(p)%sw)+0.5, float64(int(p)/sw)+0.5
		bu := int(fx*r.ux + fy*r.uy - r.minU)
		bv := int(fx*vx + fy*vy - r.minV)
		hu[clampi(bu, 0, nu-1)]++
		hv[clampi(bv, 0, nv-1)]++
	}
	trim := func(h []int32, full, ext float64) (int, int) {
		a, b := 0, len(h)-1
		for a < b && float64(h[a]) < 0.5*full && float64(a) < 0.1*ext {
			a++
		}
		for b > a && float64(h[b]) < 0.5*full && float64(len(h)-1-b) < 0.1*ext {
			b--
		}
		return a, b
	}
	a, b := trim(hu, lenV, lenU)
	c, d := trim(hv, lenU, lenV)
	nr := r
	nr.maxU = math.Min(r.maxU, r.minU+float64(b+1))
	nr.minU = r.minU + float64(a)
	nr.maxV = math.Min(r.maxV, r.minV+float64(d+1))
	nr.minV = r.minV + float64(c)
	if nr.maxU <= nr.minU || nr.maxV <= nr.minV {
		nr = r
	}
	return nr, float64(len(pix)) / nr.area()
}

// ---------- разделение слипшихся фото ----------

type cutCand struct {
	proj   []float64
	axis   [2]float64
	t      float64
	valley bool
}

func projections(pix []int32, sw int, ax, ay float64) ([]float64, float64, float64) {
	pr := make([]float64, len(pix))
	mn, mx := math.Inf(1), math.Inf(-1)
	for i, p := range pix {
		v := (float64(int(p)%sw)+0.5)*ax + (float64(int(p)/sw)+0.5)*ay
		pr[i] = v
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
	}
	return pr, mn, mx
}

// кандидаты разреза по профилю: узкие «долины» и (при низкой заполненности) ступеньки
func cutPositions(hist []int32, fill float64) (valleys []int, steps []int) {
	nb := len(hist)
	if nb < 20 {
		return
	}
	var maxc int32
	for _, h := range hist {
		if h > maxc {
			maxc = h
		}
	}
	if maxc == 0 {
		return
	}
	mc := float64(maxc)
	lo, hi := int(0.1*float64(nb)), int(0.9*float64(nb))
	avg := func(a, b int) float64 {
		a, b = clampi(a, 0, nb-1), clampi(b, 0, nb-1)
		s := 0.0
		for i := a; i <= b; i++ {
			s += float64(hist[i])
		}
		return s / float64(b-a+1) / mc
	}
	last := -100
	for b := lo; b <= hi; b++ {
		isMin := true
		for d := -2; d <= 2; d++ {
			j := b + d
			if j >= 0 && j < nb && hist[j] < hist[b] {
				isMin = false
				break
			}
		}
		if !isMin || b-last < 6 {
			continue
		}
		al, ar := avg(b-14, b-7), avg(b+7, b+14)
		nb2 := math.Min(al, ar)
		if nb2 >= 0.25 && float64(hist[b])/mc < 0.35*nb2 {
			valleys = append(valleys, b)
			last = b
		}
	}
	if len(valleys) > 1 {
		bi := 0
		for i, b := range valleys {
			if hist[b] < hist[valleys[bi]] {
				bi = i
			}
		}
		valleys = []int{valleys[bi]}
	}
	if false && fill < 0.9 {
		type st struct {
			b int
			d float64
		}
		var all []st
		for b := lo; b <= hi; b++ {
			d := math.Abs(avg(b-4, b-1) - avg(b, b+3))
			if d > 0.18 {
				all = append(all, st{b, d})
			}
		}
		for len(all) > 0 && len(steps) < 2 {
			bi := 0
			for i := range all {
				if all[i].d > all[bi].d {
					bi = i
				}
			}
			bb := all[bi].b
			steps = append(steps, bb)
			var rest []st
			for _, a := range all {
				if absi(a.b-bb) > 10 {
					rest = append(rest, a)
				}
			}
			all = rest
		}
	}
	return
}

func bestCut(pix []int32, sw int, r rectT, fill float64, minPix, depth int) ([]int32, []int32, bool) {
	theta0 := math.Atan2(r.uy, r.ux)
	origWaste := r.area() - float64(len(pix))
	stride := maxi(1, len(pix)/150000)
	var sample []int32
	for i := 0; i < len(pix); i += stride {
		sample = append(sample, pix[i])
	}
	bestScore := math.MaxFloat64
	var bestL, bestR []int32
	for da := -8.0; da <= 8.0; da += 0.5 {
		th := theta0 + da*math.Pi/180
		for ax := 0; ax < 2; ax++ {
			cx, cy := math.Cos(th), math.Sin(th)
			if ax == 1 {
				cx, cy = -cy, cx
			}
			pr, mn, mx := projections(sample, sw, cx, cy)
			nb := int(math.Ceil(mx-mn)) + 1
			hist := make([]int32, nb)
			for _, v := range pr {
				hist[clampi(int(v-mn), 0, nb-1)]++
			}
			valleys, steps := cutPositions(hist, fill)
			try := func(b int, valley bool) {
				t := mn + float64(b) + 0.5
				var L, R []int32
				for _, p := range pix {
					if (float64(int(p)%sw)+0.5)*cx+(float64(int(p)/sw)+0.5)*cy < t {
						L = append(L, p)
					} else {
						R = append(R, p)
					}
				}
				if len(L) < minPix || len(R) < minPix {
					return
				}
				var score float64
				if valley {
					rl, _ := fitRect(L, sw)
					rr, _ := fitRect(R, sw)
					score = rl.area() + rr.area()
				} else {
					_, wl := splitRegion(L, sw, minPix, depth+1, true)
					_, wr := splitRegion(R, sw, minPix, depth+1, true)
					if wl+wr > 0.5*origWaste {
						return
					}
					score = 1e12 + wl + wr // «валидные» разрезы-долины предпочтительнее
				}
				if score < bestScore {
					bestScore, bestL, bestR = score, L, R
				}
			}
			for _, b := range valleys {
				try(b, true)
			}
			if math.Abs(da) <= 1 {
				for _, b := range steps {
					try(b, false)
				}
			}
		}
	}
	return bestL, bestR, bestL != nil
}

func splitRegion(pix []int32, sw, minPix, depth int, doSplit bool) ([]rectT, float64) {
	r, fill := fitRect(pix, sw)
	waste := r.area() - float64(len(pix))
	if !doSplit || depth >= 4 {
		return []rectT{r}, waste
	}
	l, rr, ok := bestCut(pix, sw, r, fill, minPix, depth)
	if !ok {
		return []rectT{r}, waste
	}
	a, wa := splitRegion(l, sw, minPix, depth+1, doSplit)
	b, wb := splitRegion(rr, sw, minPix, depth+1, doSplit)
	return append(a, b...), wa + wb
}

// ---------- сегментация ----------

type Params struct {
	Thresh  float64 // порог «содержимое / фон» (больше = меньше склеек)
	MinArea float64 // % площади листа
	Inset   float64
	Quality int
	Border  bool // обрезать белые рамки до внутренней границы фото
	Split   bool // разделять слипшиеся фото
	Debug   bool
}

func floodOutside(mask []uint8, w, h int) {
	// заполняет «дыры» внутри объектов (то, что не достижимо извне через фон)
	out := make([]uint8, len(mask))
	var st []int
	push := func(x, y int) {
		i := y*w + x
		if mask[i] == 0 && out[i] == 0 {
			out[i] = 1
			st = append(st, i)
		}
	}
	for x := 0; x < w; x++ {
		push(x, 0)
		push(x, h-1)
	}
	for y := 0; y < h; y++ {
		push(0, y)
		push(w-1, y)
	}
	for len(st) > 0 {
		i := st[len(st)-1]
		st = st[:len(st)-1]
		x, y := i%w, i/w
		if x > 0 {
			push(x-1, y)
		}
		if x < w-1 {
			push(x+1, y)
		}
		if y > 0 {
			push(x, y-1)
		}
		if y < h-1 {
			push(x, y+1)
		}
	}
	for i := range mask {
		if mask[i] == 0 && out[i] == 0 {
			mask[i] = 1
		}
	}
}

func components(mask []uint8, w, h, minPix int) [][]int32 {
	labels := make([]bool, len(mask))
	var res [][]int32
	var st []int32
	for s := 0; s < len(mask); s++ {
		if mask[s] == 0 || labels[s] {
			continue
		}
		var comp []int32
		st = append(st[:0], int32(s))
		labels[s] = true
		for len(st) > 0 {
			p := int(st[len(st)-1])
			st = st[:len(st)-1]
			comp = append(comp, int32(p))
			px, py := p%w, p/w
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := px+dx, py+dy
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					q := ny*w + nx
					if mask[q] == 1 && !labels[q] {
						labels[q] = true
						st = append(st, int32(q))
					}
				}
			}
		}
		if len(comp) >= minPix {
			res = append(res, comp)
		}
	}
	return res
}

type detResult struct {
	rects []rectT // в координатах оригинала
	bg    [3]int
	k     float64
	debug *image.RGBA
}

func detect(src *image.RGBA, P Params) detResult {
	W, H := src.Bounds().Dx(), src.Bounds().Dy()
	k := float64(workSize) / float64(maxi(W, H))
	if k > 1 {
		k = 1
	}
	sw, sh := maxi(1, int(float64(W)*k)), maxi(1, int(float64(H)*k))

	planes := [3][]uint8{make([]uint8, sw*sh), make([]uint8, sw*sh), make([]uint8, sw*sh)}
	for y := 0; y < sh; y++ {
		y0 := y * H / sh
		y1 := maxi(y0+1, (y+1)*H/sh)
		for x := 0; x < sw; x++ {
			x0 := x * W / sw
			x1 := maxi(x0+1, (x+1)*W/sw)
			var s [3]int
			cnt := 0
			for yy := y0; yy < y1; yy++ {
				o := yy*src.Stride + x0*4
				for xx := x0; xx < x1; xx++ {
					s[0] += int(src.Pix[o])
					s[1] += int(src.Pix[o+1])
					s[2] += int(src.Pix[o+2])
					o += 4
					cnt++
				}
			}
			for c := 0; c < 3; c++ {
				planes[c][y*sw+x] = uint8(s[c] / cnt)
			}
		}
	}
	for c := 0; c < 3; c++ {
		_ = boxBlur
	}

	// цвет фона: медиана по краям листа; если края неоднородны (фото лежит
	// вплотную к краю скана), берём самые светлые 10% краевых пикселей
	var bg [3]int
	e := mini(6, mini(sw, sh)/4)
	var edge [3][]uint8
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			if x < e || y < e || x >= sw-e || y >= sh-e {
				for c := 0; c < 3; c++ {
					edge[c] = append(edge[c], planes[c][y*sw+x])
				}
			}
		}
	}
	pct := func(v []uint8, q float64) int {
		var hist [256]int
		for _, x := range v {
			hist[x]++
		}
		acc, need := 0, int(q*float64(len(v)))
		for i := 0; i < 256; i++ {
			acc += hist[i]
			if acc >= need {
				return i
			}
		}
		return 255
	}
	var med [3]int
	for c := 0; c < 3; c++ {
		med[c] = pct(edge[c], 0.5)
	}
	uniform := 0
	for i := range edge[0] {
		ok := true
		for c := 0; c < 3; c++ {
			if absi(int(edge[c][i])-med[c]) > 12 {
				ok = false
			}
		}
		if ok {
			uniform++
		}
	}
	q := 0.5
	if float64(uniform) < 0.6*float64(len(edge[0])) {
		q = 0.9
	}
	for c := 0; c < 3; c++ {
		bg[c] = pct(edge[c], q)
	}

	diff := make([]uint8, sw*sh)
	for i := range diff {
		d := 0
		for c := 0; c < 3; c++ {
			d = maxi(d, absi(int(planes[c][i])-bg[c]))
		}
		diff[i] = uint8(d)
	}
	mk := func(th float64, open int) []uint8 {
		m := make([]uint8, sw*sh)
		for i, d := range diff {
			if float64(d) > th {
				m[i] = 1
			}
		}
		m = morph(morph(m, sw, sh, open, false), sw, sh, open, true)
		floodOutside(m, sw, sh)
		return m
	}
	minPix := maxi(50, int(P.MinArea/100*float64(sw*sh)))

	// 1) «семена»: достаточно контрастные области (внутренняя часть фото)
	hi := mk(P.Thresh, 1)
	seeds := components(hi, sw, sh, minPix)
	seedMask := make([]uint8, sw*sh)
	var rects []rectT
	for _, comp := range seeds {
		for _, p := range comp {
			seedMask[p] = 1
		}
		rs, _ := splitRegion(comp, sw, minPix, 0, P.Split)
		rects = append(rects, rs...)
	}

	// 2) очень светлые фото, не давшие семян: ищем по мягкому порогу
	lo := mk(math.Min(14, P.Thresh*0.5), 2)
	for _, comp := range components(lo, sw, sh, minPix) {
		n := 0
		for _, p := range comp {
			n += int(seedMask[p])
		}
		if float64(n) > 0.02*float64(len(comp)) {
			continue
		}
		rs, _ := splitRegion(comp, sw, minPix, 0, P.Split)
		for _, r := range rs {
			a, b := r.maxU-r.minU, r.maxV-r.minV
			if math.Min(a, b) >= 0.06*float64(maxi(sw, sh)) && float64(len(comp))/r.area() > 0.8 {
				rects = append(rects, r)
			}
		}
	}

	// фильтры: слишком вытянутые/мелкие, и области внутри других
	var good []rectT
	for _, r := range rects {
		a, b := r.maxU-r.minU, r.maxV-r.minV
		if math.Min(a, b) < 12 || math.Max(a, b)/math.Min(a, b) > 12 {
			continue
		}
		good = append(good, r)
	}
	var final []rectT
	for i, r := range good {
		inside := false
		for j, o := range good {
			if i == j || o.area() < r.area() {
				continue
			}
			all := true
			for _, c := range r.corners() {
				if !o.contains(c, 2) {
					all = false
					break
				}
			}
			if all && (o.area() > r.area() || j < i) {
				inside = true
				break
			}
		}
		if !inside {
			final = append(final, r)
		}
	}

	// порядок: сверху вниз, слева направо
	sort.SliceStable(final, func(i, j int) bool {
		ci, cj := center(final[i].corners()), center(final[j].corners())
		ri, rj := int(ci.y/(float64(sh)/6)), int(cj.y/(float64(sh)/6))
		if ri != rj {
			return ri < rj
		}
		return ci.x < cj.x
	})

	res := detResult{bg: bg, k: k}
	for _, r := range final {
		res.rects = append(res.rects, r.scaled(1/k))
	}
	return res
}
