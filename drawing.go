package sature

import (
	"fmt"
	"math"
)

// Drawing is a scene as plain steps, for any 2D library to draw: lengths are in hundredths of
// the page's height, colours final. DRAWING.md describes each step.
type Drawing struct {
	Wide  float64 `json:"wide"`
	Grain float64 `json:"grain"`
	Steps []Step  `json:"steps"`
}

// Step is one step, drawn over those before it. Which of its fields are used depends on Do.
type Step struct {
	Do       string       `json:"do"`
	Name     string       `json:"name,omitempty"`
	Color    string       `json:"color,omitempty"`
	Alpha    float64      `json:"alpha,omitempty"`
	X        float64      `json:"x,omitempty"`
	Y        float64      `json:"y,omitempty"`
	R        float64      `json:"r,omitempty"`
	From     float64      `json:"from,omitempty"`
	To       float64      `json:"to,omitempty"`
	Stops    []Stop       `json:"stops,omitempty"`
	Points   [][2]float64 `json:"points,omitempty"`
	Circles  [][4]float64 `json:"circles,omitempty"`
	Strips   [][3]float64 `json:"strips,omitempty"`
	Lines    [][4]float64 `json:"lines,omitempty"`
	Cols     int          `json:"cols,omitempty"`
	Cell     float64      `json:"cell,omitempty"`
	Colors   []string     `json:"colors,omitempty"`
	StripDim float64      `json:"strip,omitempty"`
}

// Stop is a colour, or in a curtain a strength, at a place from 0 to 1 along a gradient.
type Stop struct {
	At    float64 `json:"at"`
	Color string  `json:"color,omitempty"`
	Alpha float64 `json:"alpha,omitempty"`
}

func hexf(c rgbf) string {
	b := func(v float32) int { return int(clamp(v, 0, 1)*255 + 0.5) }
	return fmt.Sprintf("#%02x%02x%02x", b(c[0]), b(c[1]), b(c[2]))
}

// Describe is the view of the scene as a Drawing.
func (s *Scene) Describe(l Look, v View, dark bool, sky Sky) (d Drawing, err error) {
	defer func() { err = bad(s, recover(), err) }()
	b := newBuilder(s, l, v, dark, sky)
	b.each(b.element)
	u, x0 := b.u, float64(v.X0)
	r2 := func(v float64) float64 { return math.Round(v*1000) / 1000 }
	d = Drawing{Wide: r2(float64(v.X1-v.X0) / u), Grain: float64(s.grain)}
	add := func(p Step) { d.Steps = append(d.Steps, p) }
	X := func(x float64) float64 { return r2((x - x0) / u) }
	Y := func(y float64) float64 { return r2(y / u) }
	mix := func(p, q rgbf, t float32) rgbf {
		for i := range p {
			p[i] += (q[i] - p[i]) * t
		}
		return p
	}
	ease := func(p, q rgbf) (list []Stop) {
		for i := range 9 {
			t := float32(i) / 8
			list = append(list, Stop{At: r2(float64(t)), Color: hexf(mix(p, q, smooth(0, 1, t)))})
		}
		return list
	}
	// an outline across the view, its needless points left out
	outline := func(at func(x int) float32) (pts [][2]float64) {
		var all [][2]float64
		for x := max(0, v.X0-2); x < min(v.W, v.X1+2); x++ {
			all = append(all, [2]float64{(float64(x) + 0.5 - x0) / u, float64(at(x)) / u})
		}
		pts = thin(all, 0.02)
		for i := range pts {
			pts[i] = [2]float64{r2(pts[i][0]), r2(pts[i][1])}
		}
		return pts
	}
	for _, layer := range b.out {
		switch l := layer.(type) {
		case gradient:
			var stops []Stop
			for i := range 17 {
				at := float64(i) / 16
				stops = append(stops, Stop{At: r2(at), Color: hexf(l[min(len(l)-1, int(at*float64(len(l))))])})
			}
			add(Step{Do: "wash", Stops: stops})
		case glow:
			add(Step{Do: "glow", X: X(float64(l.cx)), Y: Y(float64(l.cy)), R: Y(float64(l.r)), Color: hexf(l.c), Alpha: r2(float64(l.strength))})
		case *ridge:
			top := outline(func(x int) float32 { return l.top[x] })
			if l.shadow > 0 {
				add(Step{Do: "shade", Points: top, R: Y(float64(l.shadowLen)), Alpha: r2(float64(l.shadow))})
			}
			if l.mistY == l.mistY {
				add(Step{Do: "land", Points: top, From: Y(float64(l.mistY)), To: Y(float64(l.mistY + l.depth)), Stops: ease(l.base, l.mist)})
			} else {
				add(Step{Do: "crest", Points: top, R: Y(float64(l.depth)), Stops: ease(l.base, l.mist), StripDim: 0.5})
			}
			if l.capTo != nil {
				low := outline(func(x int) float32 { return max(l.top[x], l.capTo[x]) })
				pts := append([][2]float64(nil), top...)
				for i := len(low) - 1; i >= 0; i-- {
					pts = append(pts, low[i])
				}
				add(Step{Do: "shape", Points: pts, Color: hexf(l.cap), Alpha: 1})
			}
		case shapes:
			var dots [][4]float64
			var last rgbf
			for i, one := range l {
				x, y, r := float64(one.x0+one.x1)/2, float64(one.y0+one.y1)/2, float64(one.x1-one.x0)/2
				if len(l) == 2 && i == 1 { // the moon's lit part
					k, side := math.Cos(2*math.Pi*sky.Phase), 1.0
					if sky.Phase >= 0.5 {
						side = -1
					}
					var pts [][2]float64
					for j := range 49 {
						a := math.Pi * (float64(j)/48 - 0.5)
						pts = append(pts, [2]float64{X(x + side*r*math.Cos(a)), Y(y + r*math.Sin(a))})
					}
					for j := range 49 {
						a := math.Pi * (0.5 - float64(j)/48)
						pts = append(pts, [2]float64{X(x + side*k*r*math.Cos(a)), Y(y + r*math.Sin(a))})
					}
					add(Step{Do: "shape", Name: "moon", Points: pts, Color: hexf(one.c), Alpha: 1})
					continue
				}
				dots, last = append(dots, [4]float64{X(x), Y(y), Y(r), r2(float64(one.alpha))}), one.c
				if len(l) == 2 {
					add(Step{Do: "dots", Circles: dots, Color: hexf(last)})
				}
			}
			if len(l) != 2 && len(l) > 0 {
				add(Step{Do: "dots", Circles: dots, Color: hexf(last)})
			}
		case *field:
			cell := 2.0
			g := Step{Do: "patch", Cols: int(d.Wide/cell) + 2, Cell: cell}
			for y := range int(100/cell) + 2 {
				for x := range g.Cols {
					i := min(l.gw-1, max(0, int((float64(x)*cell*u+x0)/float64(l.step)+0.5)))
					j := min(len(l.g)/l.gw-1, int(float64(y)*cell*u/float64(l.step)+0.5))
					g.Colors = append(g.Colors, hexf(l.g[j*l.gw+i]))
				}
			}
			add(g)
		case *aurora:
			for k, foot := range l.foot {
				p := Step{Do: "curtain", R: Y(float64(l.tall)), Color: hexf(l.c[k]), StripDim: 0.3}
				for x := 0.0; x < d.Wide; x += p.StripDim {
					i := min(v.W-1, int((x+p.StripDim/2)*u+x0))
					if a := l.light[k][i] * l.a; a > 0.01 {
						p.Strips = append(p.Strips, [3]float64{r2(x), Y(float64(foot[i])), r2(float64(a))})
					}
				}
				for i := range 25 {
					at := -0.12 + 1.72*float64(i)/24
					p.Stops = append(p.Stops, Stop{At: r2(at), Alpha: r2(float64(smooth(-0.12, 0.08, float32(at))) * math.Exp(-math.Max(0, at)*2.6))})
				}
				add(p)
			}
		case *water:
			p := Step{Do: "mirror", Y: Y(float64(l.y)), Color: hexf(l.c), Alpha: r2(float64(l.tint)), To: r2(float64(l.tint) + 0.25), StripDim: 0.25}
			for y := p.Y; y < 100; y += p.StripDim {
				depth := (y - p.Y) / (100 - p.Y)
				dd := y - p.Y
				from := p.Y - dd*float64(l.squash) + float64(l.ripple)*depth*(noise(l.key, dd*2.2)-0.5)*3
				side := float64(l.ripple) * depth * 1.5 * (noise(l.key+3, dd*3) - 0.5) * 2
				p.Strips = append(p.Strips, [3]float64{r2(y), r2(math.Max(0, math.Min(p.Y, from))), r2(side)})
				// glints: runs of light across this strip
				start, sum, n := -1.0, 0.0, 0.0
				for x := 0.0; x <= d.Wide+0.5; x += 0.5 {
					g := float64(smooth(0.5, 0.8, float32(fbm2(l.key+9, (x+x0/u)/(5+9*depth), dd*(3.4-1.8*depth), 3)))) * 0.3 * float64(l.ripple) * (0.3 + depth)
					on := g > 0.012 && x < d.Wide
					if on {
						if start < 0 {
							start = x
						}
						sum, n = sum+g, n+1
					} else if start >= 0 {
						p.Lines = append(p.Lines, [4]float64{r2(start - 0.25), r2(y), r2(x - 0.25), r2(sum / n * 1.2)})
						start, sum, n = -1, 0, 0
					}
				}
			}
			add(p)
		default:
			return d, fmt.Errorf("scene %s: no steps yet for %T", s.ID, layer)
		}
	}
	return d, nil
}

// thin leaves out the points a line without them passes within far of.
func thin(p [][2]float64, far float64) [][2]float64 {
	if len(p) < 3 {
		return append([][2]float64(nil), p...)
	}
	a, b := p[0], p[len(p)-1]
	most, at := 0.0, 0
	for i := 1; i < len(p)-1; i++ {
		on := a[1] + (b[1]-a[1])*(p[i][0]-a[0])/(b[0]-a[0])
		if d := math.Abs(p[i][1] - on); d > most {
			most, at = d, i
		}
	}
	if most <= far {
		return [][2]float64{a, b}
	}
	return append(thin(p[:at+1], far), thin(p[at:], far)[1:]...)
}
