package sature

import (
	"math"
	"strings"
)

// Move is a small picture with see-through parts that moves over a scene, which itself stays
// still: a cloud, a bird, a boat. It is W × H pixels, shown at Wide × High, and Frames is its
// way through one play. Stay says it may rest where it stops; any other has faded out by then.
type Move struct {
	W, H       int
	Pix        []byte // RGBA, not premultiplied
	Wide, High float64
	Stay       bool
	Frames     []Frame
}

// Frame is where a Move is at At, 0 to 1 of the play: its top left corner from the view's, in
// pixels; Turn in degrees and Flap, its height's share, about its middle; and its Opacity. It
// goes evenly from one to the next; two at the same At are a jump, made out of sight.
type Frame struct {
	At, X, Y, Turn, Flap, Opacity float64
}

// slowing is how long a play takes to come to rest at its end.
const slowing = 2.0

// Advance is how far the scene's own time goes in a play of so many seconds, less than those
// as it slows to a stop: the next play goes on from there.
func Advance(seconds float64) float64 { return seconds - slowing/2 }

// Moves says whether anything in the scene can move.
func (s *Scene) Moves() bool {
	for _, e := range s.elements {
		if e.XMLName.Local == "move" {
			return true
		}
	}
	return false
}

// Play is what moves over the view of the scene for a play of so many seconds, from a time of
// the scene's own, 0 at first.
func (s *Scene) Play(l Look, v View, dark bool, sky Sky, from, seconds float64) (moves []Move, err error) {
	defer func() { err = bad(s, recover(), err) }()
	b := newBuilder(s, l, v, dark, sky)
	b.each(func(e *node) {
		switch e.XMLName.Local {
		case "sky", "ridge", "water":
			b.element(e) // names the colours the moving parts are told in
		case "move":
			moves = append(moves, b.move(e, v, from, seconds)...)
		}
	})
	return moves, nil
}

// sprite is a drawing in its own units, high tall and wide across: how much of each point it
// covers, 0 to 1. A soft one is drawn at a quarter of its size.
type sprite struct {
	wide, high float64
	soft       bool
	at         func(x, y float64) float64
}

func (b *builder) move(e *node, v View, from, seconds float64) (list []Move) {
	page, tall := float64(v.X1-v.X0), float64(v.H)
	size, y := b.n(e, "size", 10)*b.u, b.n(e, "y", 30)/100*tall
	takes, start := b.n(e, "seconds", 60), b.n(e, "start", 0.3)
	strength := b.n(e, "opacity", 1)
	fill := okOf(b.colour(e.attr("fill"))).rgb()

	// add plays one piece: where it is at a time of the scene's own, and once, as a share of
	// its way that starts over out of sight, when it goes round.
	add := func(sp sprite, high float64, stay bool, round func(t float64) float64, at func(t float64) Frame) {
		m := Move{High: high, Wide: high * sp.wide / sp.high, Stay: stay}
		m.W, m.H, m.Pix = sp.draw(m.Wide, m.High, fill)
		put := func(t, own float64) {
			f := at(own)
			f.At, f.X, f.Y = t/seconds, f.X-m.Wide/2, f.Y-m.High/2
			f.Opacity *= strength
			if !stay {
				f.Opacity *= float64(smooth(0, 1.2, float32(t)) * smooth(float32(seconds), float32(seconds-slowing), float32(t)))
			}
			m.Frames = append(m.Frames, f)
		}
		const steps = 48
		last, before := 0.0, 0.0
		for i := range steps + 1 {
			t := seconds * float64(i) / steps
			own := from + clock(t, seconds)
			if round != nil {
				now := round(own)
				if i > 0 && math.Floor(now) > math.Floor(last) {
					// the end of its way, then its start, at the moment between the two steps
					turn := own - (now-math.Floor(now))*takes
					when := t - seconds/steps*(own-turn)/(own-before)
					put(when, turn-1e-6)
					put(when, turn+1e-6)
				}
				last = now
			}
			put(t, own)
			before = own
		}
		list = append(list, m)
	}
	share := func(off float64) func(t float64) float64 {
		return func(t float64) float64 { return start + off + t/takes }
	}
	part := func(v float64) float64 { return v - math.Floor(v) }
	wave := func(t, period, off float64) float64 { return math.Sin(2 * math.Pi * (t/period + off)) }

	switch shape := e.attr("shape"); shape {
	case "cloud", "sail", "canoe":
		sp := map[string]sprite{"cloud": cloud, "sail": sail, "canoe": canoe}[shape]
		wide := size * sp.wide / sp.high
		way := share(0)
		add(sp, size, true, way, func(t float64) Frame {
			x := -wide/2 + part(way(t))*(page+wide)
			f := Frame{X: x, Y: y, Flap: 1, Opacity: 1}
			if shape != "cloud" { // boats go the other way, and ride the water a little
				f.X, f.Y, f.Turn = page-x, y+0.2*b.u*wave(t, 7, 0), 1.1*wave(t, 9, 0.2)
			}
			return f
		})
	case "mist":
		wide := 1.3 * page / size
		sp := sprite{wide: wide, high: 1, soft: true, at: bank(wide)}
		add(sp, size, true, nil, func(t float64) Frame {
			return Frame{X: page * (0.5 + 0.12*wave(t, takes*2, start)), Y: y, Flap: 1, Opacity: 1}
		})
	case "birds":
		for i, at := range [][3]float64{{0, 0, 1}, {-2.6, -0.8, 0.85}, {-3.2, 1.7, 0.9}} {
			way := share(0)
			room := size * 16 // the last of them is off the page before the first comes back
			add(bird, size*at[2], false, way, func(t float64) Frame {
				// they glide, with two slow beats now and then
				beat, flap := math.Mod(t+float64(i)*2.7, 9), 1.0
				if beat > 5.4 && beat < 8.4 {
					flap = 1 - 0.6*math.Pow(math.Sin((beat-5.4)/1.5*math.Pi), 2)
				}
				return Frame{X: -room/2 + part(way(t))*(page+room) + at[0]*size*2, Y: y + at[1]*size*2 + 0.4*b.u*wave(t, 11, float64(i)*0.3), Flap: flap, Opacity: 1}
			})
		}
	case "hawk":
		x := b.n(e, "x", 60) / 100 * page
		add(bird, size, false, nil, func(t float64) Frame {
			return Frame{X: x + 10*b.u*wave(t, takes, start+0.25), Y: y + 4*b.u*wave(t, takes, start), Flap: 1, Opacity: 1}
		})
	case "snow", "leaves":
		sp, turn := dot, 0.0
		if shape == "leaves" {
			sp, turn = leaf, 130
		}
		for range int(b.n(e, "count", 10)) {
			x, off, lean, big := b.rng.next(), b.rng.next(), b.rng.next(), 0.7+0.6*b.rng.next()
			way := share(off)
			add(sp, size*big, false, way, func(t float64) Frame {
				p := part(way(t))
				return Frame{X: page*x + 5*b.u*wave(p, 1, lean), Y: -size*2 + p*(tall+size*4), Turn: 360*lean + turn*p, Flap: 1, Opacity: 1}
			})
		}
	case "fireflies", "stars":
		sp, low := spark, 0.0
		if shape == "stars" {
			sp, low = dot, 0.5 // never dimmer than half
		}
		top, bottom := b.n(e, "top", 5)/100*tall, b.n(e, "bottom", 30)/100*tall
		for range int(b.n(e, "count", 5)) {
			x, yy, off, wander := b.rng.next(), b.rng.next(), b.rng.next(), b.rng.next()
			add(sp, size, false, nil, func(t float64) Frame {
				f := Frame{X: page * (0.03 + 0.94*x), Y: top + (bottom-top)*yy, Flap: 1}
				glow := 0.5 + 0.5*wave(t, takes, off)
				if shape == "fireflies" {
					glow = math.Max(0, glow*1.6-0.6)
					f.X += 2.5 * b.u * wave(t, takes*2.3, wander)
					f.Y += 2 * b.u * wave(t, takes*3.1, off)
				}
				f.Opacity = low + (1-low)*glow
				return f
			})
		}
	case "lights":
		x := b.n(e, "x", 50) / 100 * page
		add(light, size, false, nil, func(t float64) Frame {
			return Frame{X: x + 5*b.u*wave(t, takes, start), Y: y, Flap: 1, Opacity: 0.5 + 0.15*wave(t, takes*1.3, start)}
		})
	default:
		panic(badScene("nothing moves as " + shape))
	}
	return list
}

// clock is the scene's own time t seconds into a play: it goes evenly, then slows to a stop.
func clock(t, seconds float64) float64 {
	if s := t - (seconds - slowing); s > 0 {
		return t - s*s/(2*slowing)
	}
	return t
}

func (s sprite) draw(wide, high float64, c rgbf) (w, h int, px []byte) {
	scale := 1.0
	if s.soft {
		scale = 0.25
	}
	w, h = max(1, int(math.Ceil(wide*scale))), max(1, int(math.Ceil(high*scale)))
	px = make([]byte, w*h*4)
	var rgb [3]byte
	for i := range c {
		rgb[i] = byte(clamp(c[i]*255+0.5, 0, 255))
	}
	const n = 3 // points a side in each pixel, for smooth edges
	for y := range h {
		for x := range w {
			sum := 0.0
			for k := range n * n {
				sx, sy := (float64(k%n)+0.5)/n, (float64(k/n)+0.5)/n
				sum += min(1, max(0, s.at((float64(x)+sx)/float64(w)*s.wide, (float64(y)+sy)/float64(h)*s.high)))
			}
			copy(px[(y*w+x)*4:], []byte{rgb[0], rgb[1], rgb[2], byte(sum/(n*n)*255 + 0.5)})
		}
	}
	return w, h, px
}

func in(ok bool) float64 {
	if ok {
		return 1
	}
	return 0
}

func near(x, y, cx, cy, r float64) bool { return (x-cx)*(x-cx)+(y-cy)*(y-cy) < r*r }

// The drawings, each facing the way it goes.
var (
	cloud = sprite{wide: 20, high: 7, at: func(x, y float64) float64 {
		for _, p := range [][3]float64{{2.6, 5, 2}, {5.2, 3.9, 2.4}, {9.2, 3.1, 3}, {13.2, 4, 2.4}, {16.4, 4.7, 2}, {18, 5.3, 1.5}} {
			if near(x, y, p[0], p[1], p[2]) {
				return min(1, (7-y)/4.6)
			}
		}
		return 0
	}}
	bird = sprite{wide: 24, high: 10, at: func(x, y float64) float64 {
		// two wings, each an arc that thins towards its tip
		d := math.Abs(x-12) / 11
		if d > 1 {
			return 0
		}
		mid := 5.6 - 4.4*math.Sin(math.Min(1, d*1.25)*math.Pi*0.62) + 1.6*d*d
		return in(math.Abs(y-mid) < 1.05*(1-d*0.75))
	}}
	sail = sprite{wide: 12, high: 15, at: func(x, y float64) float64 {
		hull := y > 9.2 && y < 11.2 && math.Abs(x-6) < 5-(y-9.2)*(y-9.2)*0.55
		front := x > 6.5 && y > 1.6 && y < 8.6 && x < 6.5+3.4*math.Sqrt((y-1.6)/7)
		back := x < 5.6 && y > 2.8 && y < 8.6 && x > 5.6-3*math.Pow((y-2.8)/5.8, 0.8)
		mast := math.Abs(x-6.05) < 0.17 && y > 1.2 && y < 9.6
		if hull || front || back || mast {
			return 1
		}
		return 0.2 * in(y > 11.5 && math.Abs(x-6) < 4.4-(y-11.5)*0.7)
	}}
	canoe = sprite{wide: 18, high: 9, at: func(x, y float64) float64 {
		d := (x - 9) / 8.6
		hull := math.Abs(d) < 1 && y > 5.3-1.7*d*d && y < 6.9-1.1*d*d*d*d-1.2*d*d
		roof := near(x, y*1.35, 8.4, 7.2, 3.1) && y < 5.4
		pole := math.Abs(x-13.4-(y-3.6)*-0.35) < 0.14 && y > 1.2 && y < 6
		if hull || roof || pole {
			return 1
		}
		return 0.2 * in(y > 7.2 && math.Abs(x-9) < 6.4-(y-7.2)*1.6)
	}}
	leaf = sprite{wide: 10, high: 10, at: func(x, y float64) float64 {
		return in(near(x, y, 1.6, 5, 5.6) && near(x, y, 8.4, 5, 5.6))
	}}
	dot   = sprite{wide: 2, high: 2, at: func(x, y float64) float64 { return in(near(x, y, 1, 1, 0.95)) }}
	spark = sprite{wide: 8, high: 8, at: func(x, y float64) float64 {
		d2 := (x-4)*(x-4) + (y-4)*(y-4)
		return max(in(d2 < 0.9), 0.45*math.Exp(-d2/3.2)*float64(smooth(16, 8, float32(d2))))
	}}
	light = sprite{wide: 16, high: 12, soft: true, at: func(x, y float64) float64 {
		dx, dy := (x-8)/8, (y-8.4)/8.4
		if y > 8.4 {
			dy = (y - 8.4) / 3.6
		}
		return 0.75 * float64(smooth(1, 0, float32(math.Sqrt(dx*dx+dy*dy))))
	}}
)

// bank is mist's drawing: two long banks, each fading to nothing at its edge.
func bank(wide float64) func(x, y float64) float64 {
	return func(x, y float64) float64 {
		a := 0.0
		for _, p := range [][3]float64{{0.32, 0.5, 0.4}, {0.74, 0.55, 0.3}} {
			dx, dy := (x/wide-p[0])/p[2], (y-p[1])/0.45
			a = max(a, float64(smooth(1, 0, float32(math.Sqrt(dx*dx+dy*dy)))))
		}
		return a
	}
}

// pick is an attribute's value for the view: "a | b" is a for a wide one and b for a phone's.
func pick(v string, tall bool) string {
	wide, phone, two := strings.Cut(v, "|")
	if two && tall {
		return strings.TrimSpace(phone)
	}
	return strings.TrimSpace(wide)
}
