package sature

import (
	"math"
	"runtime"
	"sync"
)

// The drawing kit: each layer adds itself to one row of gamma sRGB floats, columns x0 to x1
// of the picture, and the row is dithered to 8 bits at the end, so gradients never band.

type layer interface {
	row(y int, buf []float32, x0, x1 int)
}

type rgbf [3]float32

func fmix(z uint32) uint32 {
	z = (z ^ z>>16) * 0x85ebca6b
	z = (z ^ z>>13) * 0xc2b2ae35
	return z ^ z>>16
}

func unit(h uint32) float64 { return float64(h) / 4294967296 }

// rng is SplitMix32 over the seed.
type rng struct{ s, key uint32 }

func newRng(seed uint32) *rng { return &rng{seed, fmix(seed ^ 0x5bd1e995)} }
func (r *rng) next() float64 {
	r.s += 0x9e3779b9
	return unit(fmix(r.s))
}

func fade(f float64) float64 { return f * f * f * (f*(f*6-15) + 10) }

func noise(key uint32, x float64) float64 {
	i := math.Floor(x)
	n := uint32(int32(i))
	a := unit(fmix(key + n*0x27d4eb2d))
	b := unit(fmix(key + (n+1)*0x27d4eb2d))
	return a + (b-a)*fade(x-i)
}

func fbm(key uint32, x float64, octaves int, gain float64) float64 {
	sum, amp, norm, f := 0.0, 1.0, 0.0, 1.0
	for o := range octaves {
		sum += amp * noise(key+uint32(o)*1013, x*f)
		norm += amp
		amp *= gain
		f *= 2
	}
	return sum / norm
}

func cell(key, a, b uint32) float64 { return unit(fmix(key + a*0x27d4eb2d + b*0x165667b1)) }

func noise2(key uint32, x, y float64) float64 {
	fi, fj := math.Floor(x), math.Floor(y)
	i, j := uint32(int32(fi)), uint32(int32(fj))
	ux, uy := fade(x-fi), fade(y-fj)
	a := cell(key, i, j) + (cell(key, i+1, j)-cell(key, i, j))*ux
	b := cell(key, i, j+1) + (cell(key, i+1, j+1)-cell(key, i, j+1))*ux
	return a + (b-a)*uy
}

func fbm2(key uint32, x, y float64, octaves int) float64 {
	sum, amp, norm, f := 0.0, 1.0, 0.0, 1.0
	for o := range octaves {
		sum += amp * noise2(key+uint32(o)*1013, x*f, y*f)
		norm += amp
		amp *= 0.5
		f *= 2
	}
	return sum / norm
}

func perlin2(key uint32, x, y float64) float64 {
	fi, fj := math.Floor(x), math.Floor(y)
	i, j := uint32(int32(fi)), uint32(int32(fj))
	fx, fy := x-fi, y-fj
	dot := func(a, b uint32, dx, dy float64) float64 {
		s, c := math.Sincos(cell(key, a, b) * 2 * math.Pi)
		return c*dx + s*dy
	}
	ux, uy := fade(fx), fade(fy)
	p, q := dot(i, j, fx, fy), dot(i, j+1, fx, fy-1)
	a := p + (dot(i+1, j, fx-1, fy)-p)*ux
	b := q + (dot(i+1, j+1, fx-1, fy-1)-q)*ux
	return 0.5 + (a+(b-a)*uy)*0.7
}

func clamp(v, lo, hi float32) float32 { return min(hi, max(lo, v)) }

func smooth(e0, e1, x float32) float32 {
	t := clamp((x-e0)/(e1-e0), 0, 1)
	return t * t * (3 - 2*t)
}

func sqrt(v float32) float32 { return float32(math.Sqrt(float64(v))) }

func put(b []float32, c rgbf, a float32) {
	b = b[:3]
	b[0] += (c[0] - b[0]) * a
	b[1] += (c[1] - b[1]) * a
	b[2] += (c[2] - b[2]) * a
}

// gradient is the sky: one colour a row.
type gradient []rgbf

func (g gradient) row(y int, buf []float32, x0, x1 int) {
	c := g[y]
	for i := 0; i < len(buf); i += 3 {
		buf[i], buf[i+1], buf[i+2] = c[0], c[1], c[2]
	}
}

// glow blends its colour in by strength times a gaussian of distance.
type glow struct {
	cx, cy, r float32
	c         rgbf
	strength  float32
}

func (g glow) row(y int, buf []float32, x0, x1 int) {
	dy := float32(y) + 0.5 - g.cy
	if dy > g.r*3 || dy < -g.r*3 {
		return
	}
	for x := max(x0, int(g.cx-g.r*3)); x < min(x1, int(g.cx+g.r*3)+1); x++ {
		dx := float32(x) + 0.5 - g.cx
		put(buf[(x-x0)*3:], g.c, g.strength*float32(math.Exp(-float64((dx*dx+dy*dy)/(g.r*g.r)))))
	}
}

// ridge is land or water below the line top, turning from base to mist lower down.
type ridge struct {
	top               []float32
	base, mist        rgbf
	depth             float32
	shadow, shadowLen float32
	mistY             float32 // NaN: the mist follows the crest
	min               float32
	cap               rgbf
	capTo             []float32 // the snow's lower edge, nil for none
	stretch           []float32
}

func (r *ridge) ready() *ridge {
	r.min = float32(math.Inf(1))
	r.stretch = make([]float32, len(r.top))
	for x, t := range r.top {
		r.min = min(r.min, t)
		s := (r.top[min(len(r.top)-1, x+1)] - r.top[max(0, x-1)]) / 2
		r.stretch[x] = sqrt(1 + s*s)
	}
	r.min -= r.shadowLen + 2
	return r
}

func (r *ridge) row(y int, buf []float32, x0, x1 int) {
	fy := float32(y) + 0.5
	if fy < r.min {
		return
	}
	flat := r.mistY == r.mistY
	var t float32
	if flat {
		t = smooth(r.mistY, r.mistY+r.depth, fy)
	}
	for x := x0; x < x1; x++ {
		b := buf[(x-x0)*3:]
		d := (fy - r.top[x]) / r.stretch[x]
		if d < -0.5 {
			if r.shadow > 0 && d > -r.shadowLen {
				k := 1 + d/r.shadowLen
				a := 1 - r.shadow*k*k
				b[0] *= a
				b[1] *= a
				b[2] *= a
			}
			continue
		}
		if !flat {
			t = smooth(0, r.depth, fy-r.top[x])
		}
		c0 := rgbf{
			r.base[0] + (r.mist[0]-r.base[0])*t,
			r.base[1] + (r.mist[1]-r.base[1])*t,
			r.base[2] + (r.mist[2]-r.base[2])*t,
		}
		if r.capTo != nil {
			put(c0[:], r.cap, smooth(1.2, -1.2, fy-r.capTo[x]))
		}
		put(b, c0, min(d+0.5, 1))
	}
}

// shape is one flat colour within a signed distance, its edge antialiased or soft.
type shape struct {
	x0, y0, x1, y1 float32
	c              rgbf
	alpha, soft    float32
	sdf            func(x, y float32) float32
	discs          [][3]float32 // what Describe draws it by: circles, x, y and r,
	poly           [][2]float32 // and an outline
}

type shapes []shape

func (l shapes) row(y int, buf []float32, x0, x1 int) {
	fy := float32(y) + 0.5
	for i := range l {
		s := &l[i]
		if fy < s.y0-s.soft || fy > s.y1+s.soft {
			continue
		}
		for x := max(x0, int(math.Floor(float64(s.x0-s.soft)))); x < min(x1, int(s.x1+s.soft)+1); x++ {
			d := s.sdf(float32(x)+0.5, fy)
			if d > s.soft {
				continue
			}
			cov := clamp(0.5-d, 0, 1)
			if s.soft > 0.5 {
				cov = smooth(s.soft, -s.soft, d)
			}
			put(buf[(x-x0)*3:], s.c, cov*s.alpha)
		}
	}
}

func circle(cx, cy, r float32) func(x, y float32) float32 {
	return func(x, y float32) float32 {
		dx, dy := x-cx, y-cy
		return sqrt(dx*dx+dy*dy) - r
	}
}

// field is a colour worked out on a grid step pixels apart and blended between.
type field struct {
	step, gw int
	g        []rgbf
}

func newField(w, h, step int, fn func(x, y float32) rgbf) *field {
	f := &field{step: step, gw: w/step + 2}
	gh := h/step + 2
	f.g = make([]rgbf, f.gw*gh)
	for k := range f.g {
		f.g[k] = fn(float32(k%f.gw*step), float32(k/f.gw*step))
	}
	return f
}

func (f *field) row(y int, buf []float32, x0, x1 int) {
	j, ty := y/f.step, float32(y%f.step)/float32(f.step)
	for x := x0; x < x1; x++ {
		i, tx := x/f.step, float32(x%f.step)/float32(f.step)
		p, q := f.g[j*f.gw+i:], f.g[(j+1)*f.gw+i:]
		for c := range 3 {
			a := p[0][c] + (p[1][c]-p[0][c])*tx
			b := q[0][c] + (q[1][c]-q[0][c])*tx
			buf[(x-x0)*3+c] = a + (b-a)*ty
		}
	}
}

// contours are the lines where a smooth field crosses each level.
type contours struct {
	step, gw     int
	g            []float32
	width, alpha float32
	c            rgbf
}

func (l *contours) row(y int, buf []float32, x0, x1 int) {
	st := float32(l.step)
	j, ty := y/l.step, float32(y%l.step)/st
	for x := x0; x < x1; x++ {
		i, tx := x/l.step, float32(x%l.step)/st
		k := j*l.gw + i
		g0, g1, g2, g3 := l.g[k], l.g[k+1], l.g[k+l.gw], l.g[k+l.gw+1]
		a, b := g0+(g1-g0)*tx, g2+(g3-g2)*tx
		v := a + (b-a)*ty
		dx, dy := ((g1-g0)*(1-ty)+(g3-g2)*ty)/st, (b-a)/st
		e := v - float32(math.Floor(float64(v)+0.5))
		if e < 0 {
			e = -e
		}
		cov := clamp(l.width/2+0.5-e/(sqrt(dx*dx+dy*dy)+1e-6), 0, 1)
		if cov > 0 {
			put(buf[(x-x0)*3:], l.c, cov*l.alpha)
		}
	}
}

// render draws columns x0 to x1 of the layers into RGBA bytes, with fine grain that dithers
// the gradients. The grain runs from the picture's left edge, so a part matches the whole.
func render(layers []layer, h, x0, x1 int, seed uint32, grain float32) []byte {
	w := x1 - x0
	out := make([]byte, w*h*4)
	var wg sync.WaitGroup
	n := runtime.GOMAXPROCS(0)
	for k := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := make([]float32, w*3)
			for y := k; y < h; y += n {
				for _, l := range layers {
					l.row(y, buf, x0, x1)
				}
				hsh := fmix(seed + uint32(y)*0x632be5ab)
				for range x0 {
					hsh = hsh*1664525 + 1013904223
				}
				o := out[y*w*4:]
				for x := range w {
					hsh = hsh*1664525 + 1013904223
					g := (float32(hsh>>8&0xffff)/65536+float32(hsh>>24)/256-1)*grain + 0.5
					for c := range 3 {
						o[x*4+c] = byte(clamp(buf[x*3+c]*255+g, 0, 255))
					}
					o[x*4+3] = 255
				}
			}
		}()
	}
	wg.Wait()
	return out
}

// water mirrors the layers under it about its line, a little darker towards its colour, its
// rows shifted by ripples that grow nearer the eye.
type water struct {
	under  []layer
	y      float32
	c      rgbf
	tint   float32
	ripple float32
	u      float32
	key    uint32
	w, h   int
	squash float32
}

func (l *water) row(y int, buf []float32, x0, x1 int) {
	fy := float32(y) + 0.5
	if fy < l.y {
		return
	}
	depth := (fy - l.y) / (float32(l.h) - l.y)
	d := (fy - l.y) / l.u
	src := l.y - (fy-l.y)*l.squash + l.ripple*l.u*depth*float32(noise(l.key, float64(d*2.2))-0.5)*3
	my := int(clamp(src, 0, l.y-1))
	// what lies a ripple's shift past either end is drawn too, so a part is as the whole
	past := int(l.ripple*l.u*depth*1.5) + 1
	from, to := max(0, x0-past), min(l.w, x1+past)
	row := make([]float32, (to-from)*3)
	for _, u := range l.under {
		u.row(my, row, from, to)
	}
	w := x1 - x0
	for x := range w {
		a := l.tint + 0.25*depth
		// fine glints lying across, longer nearer the eye
		g := float32(fbm2(l.key+9, float64(x+x0)/float64(l.u*(5+9*depth)), float64(d*(3.4-1.8*depth)), 3))
		a += smooth(0.5, 0.8, g) * 0.3 * l.ripple * (0.3 + depth)
		off := int(l.ripple * l.u * depth * 1.5 * (float32(noise(l.key+3, float64(d*3)+float64(x+x0)/float64(l.u*40))) - 0.5) * 2)
		p := (min(to-1, max(from, x+x0+off)) - from) * 3
		for c := range 3 {
			buf[x*3+c] = row[p+c] + (l.c[c]-row[p+c])*min(1, a)
		}
	}
}

// aurora is curtains of light: each hangs from a wandering foot, brightest there, in streaks.
type aurora struct {
	foot  [][]float32
	light [][]float32
	tall  float32
	c     []rgbf
	a     float32
}

func (l *aurora) row(y int, buf []float32, x0, x1 int) {
	fy := float32(y) + 0.5
	for k, foot := range l.foot {
		for x := x0; x < x1; x++ {
			d := (foot[x] - fy) / l.tall
			if d < -0.12 || d > 1.6 {
				continue
			}
			v := smooth(-0.12, 0.08, d) * float32(math.Exp(-float64(max(0, d))*2.6)) * l.light[k][x]
			put(buf[(x-x0)*3:], l.c[k], min(0.95, v*l.a))
		}
	}
}
