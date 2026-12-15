package core

import (
	"sort"
)

func boxBlur(p []uint8, w, h, r int) []uint8 {
	tmp := make([]uint8, len(p))
	out := make([]uint8, len(p))
	n := 2*r + 1
	for y := 0; y < h; y++ {
		row := p[y*w : (y+1)*w]
		sum := 0
		for i := -r; i <= r; i++ {
			sum += int(row[clampi(i, 0, w-1)])
		}
		for x := 0; x < w; x++ {
			tmp[y*w+x] = uint8(sum / n)
			sum += int(row[clampi(x+r+1, 0, w-1)]) - int(row[clampi(x-r, 0, w-1)])
		}
	}
	for x := 0; x < w; x++ {
		sum := 0
		for i := -r; i <= r; i++ {
			sum += int(tmp[clampi(i, 0, h-1)*w+x])
		}
		for y := 0; y < h; y++ {
			out[y*w+x] = uint8(sum / n)
			sum += int(tmp[clampi(y+r+1, 0, h-1)*w+x]) - int(tmp[clampi(y-r, 0, h-1)*w+x])
		}
	}
	return out
}

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func morph(m []uint8, w, h, r int, isDilate bool) []uint8 {
	var edge uint8 = 1
	if isDilate {
		edge = 0
	}
	tmp := make([]uint8, len(m))
	out := make([]uint8, len(m))
	at := func(arr []uint8, x, y int) uint8 {
		if x < 0 || y < 0 || x >= w || y >= h {
			return edge
		}
		return arr[y*w+x]
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var v uint8
			if isDilate {
				v = 0
				for k := -r; k <= r; k++ {
					if at(m, x+k, y) == 1 {
						v = 1
						break
					}
				}
			} else {
				v = 1
				for k := -r; k <= r; k++ {
					if at(m, x+k, y) == 0 {
						v = 0
						break
					}
				}
			}
			tmp[y*w+x] = v
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var v uint8
			if isDilate {
				v = 0
				for k := -r; k <= r; k++ {
					if at(tmp, x, y+k) == 1 {
						v = 1
						break
					}
				}
			} else {
				v = 1
				for k := -r; k <= r; k++ {
					if at(tmp, x, y+k) == 0 {
						v = 0
						break
					}
				}
			}
			out[y*w+x] = v
		}
	}
	return out
}

func center(q [4]pt) pt {
	return pt{(q[0].x + q[1].x + q[2].x + q[3].x) / 4, (q[0].y + q[1].y + q[2].y + q[3].y) / 4}
}

func convexHull(p []pt) []pt {
	sort.Slice(p, func(i, j int) bool {
		if p[i].x != p[j].x {
			return p[i].x < p[j].x
		}
		return p[i].y < p[j].y
	})
	if len(p) < 3 {
		return p
	}
	cross := func(o, a, b pt) float64 { return (a.x-o.x)*(b.y-o.y) - (a.y-o.y)*(b.x-o.x) }
	var h []pt
	for _, q := range p {
		for len(h) >= 2 && cross(h[len(h)-2], h[len(h)-1], q) <= 0 {
			h = h[:len(h)-1]
		}
		h = append(h, q)
	}
	lo := len(h) + 1
	for i := len(p) - 2; i >= 0; i-- {
		q := p[i]
		for len(h) >= lo && cross(h[len(h)-2], h[len(h)-1], q) <= 0 {
			h = h[:len(h)-1]
		}
		h = append(h, q)
	}
	return h[:len(h)-1]
}

func orderPts(q [4]pt) [4]pt {
	tl, tr, br, bl := 0, 0, 0, 0
	for i := 1; i < 4; i++ {
		if q[i].x+q[i].y < q[tl].x+q[tl].y {
			tl = i
		}
		if q[i].x+q[i].y > q[br].x+q[br].y {
			br = i
		}
		if q[i].y-q[i].x < q[tr].y-q[tr].x {
			tr = i
		}
		if q[i].y-q[i].x > q[bl].y-q[bl].x {
			bl = i
		}
	}
	return [4]pt{q[tl], q[tr], q[br], q[bl]}
}

func maxi(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func mini(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func absi(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
