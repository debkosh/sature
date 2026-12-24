package sature

import (
	"encoding/base64"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Drawing is a scene as plain steps, for any 2D library to draw: every length finished, in
// hundredths of the page's height, and every colour a rule, so one drawing serves each hour,
// light and dark, and any colours a person picks. DRAWING.md is the format.
type Drawing struct {
	Format  int      `json:"format"`
	Scene   string   `json:"scene"`
	Name    string   `json:"name"`
	Wide    float64  `json:"wide"`
	Pages   int      `json:"pages"`
	Grain   float64  `json:"grain"`
	Colours []Slot   `json:"colours"`
	Options []Option `json:"options,omitempty"`
	Steps   []Step   `json:"steps"`
}

// Slot is a colour of the scene a person can change.
type Slot struct {
	Slot  string `json:"slot"`
	Label string `json:"label"`
	Value string `json:"value"`
}

// Option is a choice the scene offers: each of its Values, with its label if it has one.
type Option struct {
	ID     string    `json:"id"`
	Label  string    `json:"label"`
	Value  float64   `json:"value"`
	Values []float64 `json:"values"`
	Labels []string  `json:"labels,omitempty"`
}

// Step is one step, drawn over those before it. Which of its fields are used depends on Do.
type Step struct {
	Do      string             `json:"do"`
	Layer   string             `json:"layer"`
	When    string             `json:"when,omitempty"`
	With    map[string]float64 `json:"with,omitempty"`
	Name    string             `json:"name,omitempty"`
	Colors  []string           `json:"colors,omitempty"`
	Alpha   float64            `json:"alpha,omitempty"`
	X       float64            `json:"x,omitempty"`
	Y       float64            `json:"y,omitempty"`
	R       float64            `json:"r,omitempty"`
	From    float64            `json:"from,omitempty"`
	To      float64            `json:"to,omitempty"`
	Low     float64            `json:"low,omitempty"`
	High    float64            `json:"high,omitempty"`
	Shine   float64            `json:"shine,omitempty"`
	Band    float64            `json:"band,omitempty"`
	Points  [][2]float64       `json:"points,omitempty"`
	Circles [][4]float64       `json:"circles,omitempty"`
	Shapes  [][][2]float64     `json:"shapes,omitempty"`
	Strips  [][3]float64       `json:"strips,omitempty"`
	Lines   [][4]float64       `json:"lines,omitempty"`
	Stops   [][2]float64       `json:"stops,omitempty"`
	Cols    int                `json:"cols,omitempty"`
	Cell    float64            `json:"cell,omitempty"`
	Shares  []string           `json:"shares,omitempty"`
}

func option(e *node) Option {
	o := Option{ID: e.attr("id"), Label: e.attr("label"), Value: number(e.attr("value"), 0)}
	for _, c := range strings.Split(e.attr("choices"), ",") {
		if label, v, ok := strings.Cut(strings.TrimSpace(c), ":"); ok {
			o.Labels, o.Values = append(o.Labels, label), append(o.Values, number(v, 0))
		}
	}
	if o.Labels == nil {
		for v := number(e.attr("min"), 0); v <= number(e.attr("max"), 1); v++ {
			o.Values = append(o.Values, v)
		}
	}
	return o
}

// Pages3 is all three of a phone's pages, each w × h: what a home screen slides through.
func Pages3(w, h int) View { return View{W: 3 * w, H: h, X1: 3 * w, Tall: true} }

// Describe is the view of the scene as a Drawing. Elements with an option of the scene's in
// them are there once for each of its values.
func (s *Scene) Describe(v View) (d Drawing, err error) {
	defer func() { err = bad(s, recover(), err) }()
	v.Small = false
	own := *s // its options are tried in turn below
	s, own.values = &own, maps.Clone(s.values)
	// noon at a full moon: where the sun and moon are is a rule, not worked out here
	b := newBuilder(s, Look{}, v, false, Sky{Sun: 0.5, Moon: 0.5, Phase: 0.5})
	p := pen{b: b, u: b.u, x0: float64(v.X0), v: v}
	d = Drawing{Format: 1, Scene: s.ID, Name: s.Name, Wide: r3(float64(v.X1-v.X0) / b.u), Pages: 1, Grain: r3(float64(s.grain)), Options: s.Options}
	if v.Tall {
		d.Pages = 3
	}
	for _, c := range s.Colours {
		d.Colours = append(d.Colours, Slot{"c" + strconv.Itoa(c.slot), c.Label, c.Value})
	}
	layer := "back"
	for k := range s.elements {
		e := s.elements[k].in(b.tall)
		name := e.XMLName.Local
		if name == "move" { // moves over the picture, never in it (move.go)
			continue
		}
		in := layer
		if name == "sun" || name == "moon" {
			in, layer = name, "front"
		}
		option, values := s.optionOf(e)
		for _, value := range values {
			var with map[string]float64
			if option != "" {
				s.values[option], with = value, map[string]float64{option: value}
			}
			b.occurs(e, k, func() {
				for _, step := range p.steps(e) {
					step.Layer, step.When, step.With = in, e.attr("when"), with
					if n := len(d.Steps) - 1; n >= 0 && step.Do == "shapes" && step.Name == "" && d.Steps[n].joins(step) {
						d.Steps[n].Circles = append(d.Steps[n].Circles, step.Circles...)
						d.Steps[n].Shapes = append(d.Steps[n].Shapes, step.Shapes...)
						continue
					}
					d.Steps = append(d.Steps, step)
				}
			})
		}
	}
	return d, nil
}

// joins says whether t's circles and outlines can be the last ones of s.
func (s Step) joins(t Step) bool {
	return s.Do == t.Do && s.Name == "" && s.Layer == t.Layer && s.When == t.When && maps.Equal(s.With, t.With) &&
		slices.Equal(s.Colors, t.Colors) && s.Alpha == t.Alpha && (len(s.Shapes) == 0 || len(t.Circles) == 0)
}

// optionOf is the option an element's numbers come from, and its values; at most one.
func (s *Scene) optionOf(e *node) (string, []float64) {
	for _, o := range s.Options {
		for _, a := range e.Attrs {
			if a.Value == o.ID && a.Name.Local != "id" {
				return o.ID, o.Values
			}
		}
	}
	return "", []float64{0}
}

func r3(v float64) float64 { return math.Round(v*1000) / 1000 }

// pen turns what an element draws into steps.
type pen struct {
	b     *builder
	u, x0 float64
	v     View
}

func (p pen) x(x float32) float64 { return r3((float64(x) - p.x0) / p.u) }
func (p pen) l(y float32) float64 { return r3(float64(y) / p.u) }

func (p pen) points(list [][2]float32) (pts [][2]float64) {
	for _, q := range list {
		pts = append(pts, [2]float64{p.x(q[0]), p.l(q[1])})
	}
	return pts
}

// outline is a line across the view, its needless points left out.
func (p pen) outline(at func(x int) float32) (pts [][2]float64) {
	for x := max(0, p.v.X0-2); x < min(p.v.W, p.v.X1+2); x++ {
		pts = append(pts, [2]float64{(float64(x) + 0.5 - p.x0) / p.u, float64(at(x)) / p.u})
	}
	pts = thin(pts, 0.02)
	for i := range pts {
		pts[i] = [2]float64{r3(pts[i][0]), r3(pts[i][1])}
	}
	// to the picture's very edges, where its first and last columns' middles are
	pts[0][0], pts[len(pts)-1][0] = pts[0][0]-0.2, pts[len(pts)-1][0]+0.2
	pts[0][0], pts[len(pts)-1][0] = r3(pts[0][0]), r3(pts[len(pts)-1][0])
	return pts
}

// rule is a colour expression with its numbers worked out: "c2 -2 .. -5 from sky" as the
// second of four is "c2 -3 from sky".
func (b *builder) rule(s string) string {
	v := strings.TrimSpace(s)
	if in, ok := strings.CutPrefix(v, "mix("); ok {
		p := split(strings.TrimSuffix(in, ")"))
		return mixed(b.rule(p[0]), b.rule(p[1]), b.num(p[2]))
	}
	m := colourRe.FindStringSubmatch(v)
	if m == nil { // page, or a name
		return v
	}
	out := m[1]
	if m[2] != "" {
		out += " away"
	}
	if m[3] != "" {
		n := strconv.FormatFloat(r3(b.num(m[3])), 'f', -1, 64)
		if m[2] == "" && n[0] != '-' {
			n = "+" + n
		}
		out += " " + n
	}
	if m[4] != "" {
		out += " from " + m[4]
	}
	return out
}

func mixed(p, q string, t float64) string {
	if t <= 0 {
		return p
	}
	return "mix(" + p + ", " + q + ", " + strconv.FormatFloat(r3(t), 'f', -1, 64) + ")"
}

// steps are the element's, once.
func (p pen) steps(e *node) (list []Step) {
	b := p.b
	add := func(s Step) { list = append(list, s) }
	fill := func(k string) string { return b.rule(e.attr(k)) }
	had := len(b.out)
	b.element(e)
	drawn := b.out[had:]
	name := e.attr("id")
	switch kind := e.XMLName.Local; kind {
	case "sky":
		if name == "" {
			name = "sky"
		}
		s := Step{Do: "wash", Name: name, Colors: []string{fill("top")}, To: r3(b.n(e, "horizon", 100))}
		s.Colors = append(s.Colors, s.Colors[0])
		if e.attr("bottom") != "" {
			s.Colors[1] = fill("bottom")
		}
		add(s)
		return list
	case "sun", "moon":
		from, to := b.n(e, "from", 30), b.n(e, "to", 70)
		if b.arc != [2]float64{} {
			from, to = b.arc[0], b.arc[1]
		}
		s := Step{Do: kind, Colors: []string{fill("fill")}, R: r3(b.n(e, "r", 4)), Alpha: r3(b.n(e, "glow", 0.4)),
			From: p.x(float32(from / 100 * b.fw)), To: p.x(float32(to / 100 * b.fw)), Low: r3(b.n(e, "low", 60)), High: r3(b.n(e, "high", 20))}
		if kind == "moon" {
			s.Shine = r3(b.n(e, "earthshine", 0.12))
		}
		add(s)
		return list
	case "mesh":
		add(p.patch(e))
		return list
	}
	for _, one := range drawn {
		switch l := one.(type) {
		case glow:
			add(Step{Do: "glow", X: p.x(l.cx), Y: p.l(l.cy), R: p.l(l.r), Colors: []string{fill("fill")}, Alpha: r3(float64(l.strength))})
		case *ridge:
			top := p.outline(func(x int) float32 { return l.top[x] })
			if l.shadow > 0 {
				add(Step{Do: "shade", Points: top, R: p.l(l.shadowLen), Alpha: r3(float64(l.shadow)), Band: 0.25})
			}
			to := e.attr("hazeTo")
			if to == "" {
				to = "sky"
			}
			colors := []string{fill("fill"), mixed(fill("fill"), b.rule(to), b.n(e, "haze", 0))}
			if colors[0] == colors[1] { // no haze: one colour
				add(Step{Do: "land", Points: top, Colors: colors[:1]})
			} else if l.mistY == l.mistY {
				add(Step{Do: "land", Points: top, From: p.l(l.mistY), To: p.l(l.mistY + l.depth), Colors: colors})
			} else {
				add(Step{Do: "crest", Points: top, R: p.l(l.depth), Band: 0.5, Colors: colors})
			}
			if l.capTo != nil {
				low := p.outline(func(x int) float32 { return max(l.top[x], l.capTo[x]) })
				pts := append([][2]float64(nil), top...)
				for i := len(low) - 1; i >= 0; i-- {
					pts = append(pts, low[i])
				}
				add(Step{Do: "shapes", Shapes: [][][2]float64{pts}, Colors: []string{fill("snow")}, Alpha: 1})
			}
		case shapes:
			list = append(list, p.shapes(e, l)...)
		case *contours:
			add(Step{Do: "lines", Shapes: p.levels(l), Colors: []string{fill("fill")}, R: p.l(l.width), Alpha: r3(float64(l.alpha))})
		case *aurora:
			list = append(list, p.curtains(e, l)...)
		case *water:
			add(p.mirror(e, l))
		default:
			panic(badScene(fmt.Sprintf("no steps for %T", one)))
		}
	}
	if name != "" && len(list) > 0 && e.attr("fill") != "" {
		list[len(list)-1].Name = name // its colour's, for the steps after
	}
	return list
}

// shapes are an element's circles and outlines, those of one colour together where none of
// another lies between.
func (p pen) shapes(e *node, l shapes) (list []Step) {
	var c rgbf
	for i := range l {
		s := &l[i]
		if i == 0 || s.c != c {
			c = s.c
			color := p.b.rule(e.attr("fill"))
			if v := e.attr("marks"); v != "" && s.c == okOf(p.b.colour(v)).rgb() {
				color = p.b.rule(v)
			}
			list = append(list, Step{Do: "shapes", Colors: []string{color}, Alpha: 1})
		}
		at := &list[len(list)-1]
		if s.discs == nil && s.poly == nil { // a star
			at.Circles = append(at.Circles, [4]float64{p.x((s.x0 + s.x1) / 2), p.l((s.y0 + s.y1) / 2), p.l((s.x1 - s.x0) / 2), r3(float64(s.alpha))})
		}
		for _, q := range s.discs {
			at.Circles = append(at.Circles, [4]float64{p.x(q[0]), p.l(q[1]), p.l(q[2]), r3(float64(s.alpha))})
		}
		if s.poly != nil {
			at.Alpha = r3(float64(s.alpha))
			at.Shapes = append(at.Shapes, p.points(s.poly))
		}
	}
	return list
}

// patch is the mesh as each blob's share of the colour, on a grid.
func (p pen) patch(e *node) Step {
	const cell = 2.0
	s := Step{Do: "patch", Cell: cell, Cols: int(math.Ceil(float64(p.v.X1-p.v.X0)/p.u/cell)) + 1, Colors: []string{p.b.rule(e.attr("fill"))}}
	for i := range e.Kids {
		s.Colors = append(s.Colors, p.b.rule(e.Kids[i].attr("fill")))
	}
	shares := make([][]byte, len(e.Kids))
	for y := range int(100/cell) + 1 {
		for x := range s.Cols {
			for i, w := range p.b.weigh(float32(float64(x)*cell*p.u+p.x0), float32(float64(y)*cell*p.u)) {
				shares[i] = append(shares[i], byte(w*255+0.5))
			}
		}
	}
	for _, b := range shares {
		s.Shares = append(s.Shares, base64.StdEncoding.EncodeToString(b))
	}
	return s
}

func (p pen) curtains(e *node, l *aurora) (list []Step) {
	const strip = 0.3
	wide := float64(p.v.X1-p.v.X0) / p.u
	for k, foot := range l.foot {
		f := 0.0
		if len(l.foot) > 1 {
			f = float64(k) / float64(len(l.foot)-1)
		}
		s := Step{Do: "curtain", R: p.l(l.tall), Band: strip, Colors: []string{mixed(p.b.rule(e.attr("fill")), p.b.rule(e.attr("to")), f*f)}}
		for i := range int(math.Ceil(wide / strip)) {
			x := float64(i) * strip
			at := min(p.v.W-1, int((x+strip/2)*p.u+p.x0))
			if a := l.light[k][at] * l.a; a > 0.01 {
				s.Strips = append(s.Strips, [3]float64{r3(x), p.l(foot[at]), r3(float64(a))})
			}
		}
		for i := range 25 {
			at := -0.12 + 1.72*float64(i)/24
			s.Stops = append(s.Stops, [2]float64{r3(at), r3(float64(smooth(-0.12, 0.08, float32(at))) * math.Exp(-math.Max(0, at)*2.6))})
		}
		list = append(list, s)
	}
	return list
}

func (p pen) mirror(e *node, l *water) Step {
	const strip = 0.25
	wide := float64(p.v.X1-p.v.X0) / p.u
	s := Step{Do: "mirror", Y: p.l(l.y), Colors: []string{p.b.rule(e.attr("fill"))}, Alpha: r3(float64(l.tint)), To: r3(float64(l.tint) + 0.25), Band: strip}
	for i := 0; ; i++ {
		y := s.Y + float64(i)*strip
		if y >= 100 {
			return s
		}
		deep, depth := y-s.Y, (y-s.Y)/(100-s.Y)
		from := s.Y - deep*float64(l.squash) + float64(l.ripple)*depth*(noise(l.key, deep*2.2)-0.5)*3
		side := float64(l.ripple) * depth * 1.5 * (noise(l.key+3, deep*3) - 0.5) * 2
		s.Strips = append(s.Strips, [3]float64{r3(y), r3(math.Max(0, math.Min(s.Y, from))), r3(side)})
		// glints: runs of light across this strip
		start, sum, n := -1.0, 0.0, 0.0
		for x := 0.0; x <= wide+0.5; x += 0.5 {
			g := float64(smooth(0.5, 0.8, float32(fbm2(l.key+9, (x+p.x0/p.u)/(5+9*depth), deep*(3.4-1.8*depth), 3)))) * 0.3 * float64(l.ripple) * (0.3 + depth)
			if g > 0.012 && x < wide {
				if start < 0 {
					start = x
				}
				sum, n = sum+g, n+1
			} else if start >= 0 {
				s.Lines = append(s.Lines, [4]float64{r3(start - 0.25), r3(y), r3(x - 0.25), r3(sum / n * 1.2)})
				start, sum, n = -1, 0, 0
			}
		}
	}
}

// levels are the contours as lines: each cell of the grid crossed by a level gives a piece,
// and pieces that meet are joined.
func (p pen) levels(l *contours) (lines [][][2]float64) {
	type key [3]int // a grid edge: its cell, and 0 across or 1 down
	rows := len(l.g) / l.gw
	at := func(i, j int) float64 { return float64(l.g[j*l.gw+i]) + 1e-7 }
	lo, hi := l.g[0], l.g[0]
	for _, v := range l.g {
		lo, hi = min(lo, v), max(hi, v)
	}
	for n := int(math.Ceil(float64(lo))); n <= int(hi); n++ {
		level := float64(n)
		where := map[key][2]float64{}
		next := map[key][]key{}
		var order []key
		cross := func(i, j, down int) (key, bool) {
			a := at(i, j)
			q := at(i+1-down, j+down)
			if (a < level) == (q < level) {
				return key{}, false
			}
			t, k := (level-a)/(q-a), key{i, j, down}
			x, y := float64(i), float64(j)
			if down == 1 {
				y += t
			} else {
				x += t
			}
			where[k] = [2]float64{(x*float64(l.step) - p.x0) / p.u, y * float64(l.step) / p.u}
			return k, true
		}
		for j := range rows - 1 {
			for i := range l.gw - 1 {
				var on []key
				for _, c := range [4][3]int{{i, j, 0}, {i + 1, j, 1}, {i, j + 1, 0}, {i, j, 1}} {
					if k, ok := cross(c[0], c[1], c[2]); ok {
						on = append(on, k)
					}
				}
				for q := 0; q+1 < len(on); q += 2 {
					a, z := on[q], on[q+1]
					next[a], next[z] = append(next[a], z), append(next[z], a)
					order = append(order, a, z)
				}
			}
		}
		done := map[key]bool{}
		walk := func(from key) {
			var pts [][2]float64
			for k, ok := from, true; ok; {
				done[k] = true
				pts = append(pts, where[k])
				ok = false
				for _, to := range next[k] {
					if !done[to] {
						k, ok = to, true
						break
					}
				}
				if !ok && len(pts) > 2 {
					for _, to := range next[k] {
						if to == from { // a ring
							pts = append(pts, where[from])
							break
						}
					}
				}
			}
			var kept [][2]float64
			for i, q := range smoothed(pts) {
				q = [2]float64{r3(q[0]), r3(q[1])}
				if i == 0 || q != kept[len(kept)-1] {
					kept = append(kept, q)
				}
			}
			if len(kept) > 1 {
				lines = append(lines, kept)
			}
		}
		for _, k := range order { // those with an end first
			if len(next[k]) == 1 && !done[k] {
				walk(k)
			}
		}
		for _, k := range order {
			if !done[k] {
				walk(k)
			}
		}
	}
	return lines
}

// smoothed leaves out the points of a line that lie within a hair of the way past them.
func smoothed(p [][2]float64) [][2]float64 {
	if len(p) < 3 {
		return p
	}
	a, z := p[0], p[len(p)-1]
	most, at := 0.0, 0
	for i := 1; i < len(p)-1; i++ {
		dx, dy := z[0]-a[0], z[1]-a[1]
		far := math.Hypot(p[i][0]-a[0], p[i][1]-a[1])
		if long := math.Hypot(dx, dy); long > 1e-9 {
			far = math.Abs(dx*(p[i][1]-a[1])-dy*(p[i][0]-a[0])) / long
		}
		if far > most {
			most, at = far, i
		}
	}
	if most <= 0.015 {
		return [][2]float64{a, z}
	}
	return append(append([][2]float64(nil), smoothed(p[:at+1])...), smoothed(p[at:])[1:]...)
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

// oval is an outline's arc, from an angle on, turning through so much.
func oval(x, y, rx, ry float32, from, through float64) (pts [][2]float32) {
	n := max(4, int(24*through/math.Pi))
	for i := range n + 1 {
		s, c := math.Sincos(from + through*float64(i)/float64(n))
		pts = append(pts, [2]float32{x + rx*float32(c), y + ry*float32(s)})
	}
	return pts
}

// ribbon is the outline of what lies between a left and a right edge from y0 down to y1.
func ribbon(y0, y1 float32, n int, at func(y float32) (l, r float32)) [][2]float32 {
	left, right := make([][2]float32, 0, 2*n+2), make([][2]float32, 0, n+1)
	for i := range n + 1 {
		y := y0 + (y1-y0)*float32(i)/float32(n)
		l, r := at(y)
		left, right = append(left, [2]float32{l, y}), append(right, [2]float32{r, y})
	}
	for i := n; i >= 0; i-- {
		left = append(left, right[i])
	}
	return left
}

// frond is a palm leaf's outline about its rib: thin at both ends, and wider below than above.
func frond(rib [][2]float32, long float32) [][2]float32 {
	var above, below [][2]float32
	last := len(rib) - 1
	for i, q := range rib {
		a, z := rib[max(0, i-1)], rib[min(last, i+1)]
		dx, dy := z[0]-a[0], z[1]-a[1]
		d := sqrt(dx*dx+dy*dy) + 1e-6
		nx, ny := -dy/d, dx/d
		if ny < 0 {
			nx, ny = -nx, -ny // down
		}
		s := float32(i) / float32(last)
		wide := long * 0.085 * sqrt(s*4+0.05) * (1 - s)
		below = append(below, [2]float32{q[0] + nx*wide, q[1] + ny*wide})
		above = append(above, [2]float32{q[0] - nx*wide*0.55, q[1] - ny*wide*0.55})
	}
	for i := last; i >= 0; i-- {
		above = append(above, below[i])
	}
	return above
}
