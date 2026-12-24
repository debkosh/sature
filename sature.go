// Package sature draws soothing backgrounds from scene files: small SVG-like files whose
// colours are shaded by gulal and whose sun and moon follow the time. The format is in
// SPEC.md. The scenes come from dlauncher (github.com/debkosh/dlauncher), and the tests hold
// the drawing to dlauncher's own pictures.
package sature

import (
	"embed"
	"encoding/xml"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/debkosh/gulal"
)

//go:embed scenes/*.scene
var files embed.FS

// node is one element of a scene file.
type node struct {
	XMLName xml.Name
	Attrs   []xml.Attr `xml:",any,attr"`
	Kids    []node     `xml:",any"`
}

// in is the element with its attributes as a phone's page has them, or as any other has.
func (n *node) in(tall bool) *node {
	m := *n
	m.Attrs = append([]xml.Attr(nil), n.Attrs...)
	for i := range m.Attrs {
		m.Attrs[i].Value = pick(m.Attrs[i].Value, tall)
	}
	return &m
}

func (n *node) attr(k string) string {
	for _, a := range n.Attrs {
		if a.Name.Local == k {
			return a.Value
		}
	}
	return ""
}

// Colour is a part of the scene that has a colour of its own: what a person sees it called, and
// the colour it starts as.
type Colour struct {
	Label, Value string
	slot         int
}

// Scene is a scene file, ready to draw.
type Scene struct {
	ID, Name string
	Colours  []Colour // its parts, in the order a person sees them
	order    int
	Options  []Option
	values   map[string]float64 // its options, at the file's own values
	grain    float32
	elements []node
}

// Look is a scene's colours, "#rrggbb" for each of its parts, in order; one missing or not a
// colour is the scene's own. Strong keeps them strong once shaded, where a soft look eases them.
type Look struct {
	Colours []string
	Strong  bool
}

func number(s string, d float64) float64 {
	if v, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
		return v
	}
	return d
}

// Parse reads a scene file; id is the scene's, its file's name.
func Parse(id string, data []byte) (*Scene, error) {
	var root node
	if err := xml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("scene %s: %w", id, err)
	}
	s := &Scene{ID: id, Name: root.attr("name"), order: int(number(root.attr("order"), 99)), values: map[string]float64{}, grain: float32(number(root.attr("grain"), 1.6))}
	for _, e := range root.Kids {
		switch e.XMLName.Local {
		case "colour":
			slot, value := e.attr("slot"), e.attr("value")
			if !slotRe.MatchString(slot) || !hexRe.MatchString(value) {
				return nil, fmt.Errorf("scene %s: colour %q: slot %q, value %q", id, e.attr("label"), slot, value)
			}
			s.Colours = append(s.Colours, Colour{e.attr("label"), value, int(slot[1] - '0')})
		case "option":
			s.values[e.attr("id")] = number(e.attr("value"), 0)
			s.Options = append(s.Options, option(&e))
		default:
			s.elements = append(s.elements, e)
		}
	}
	return s, nil
}

// All is the scenes shipped, in order.
var All = sync.OnceValue(func() []*Scene {
	var all []*Scene
	list, _ := files.ReadDir("scenes")
	for _, f := range list {
		b, _ := files.ReadFile("scenes/" + f.Name())
		s, err := Parse(strings.TrimSuffix(f.Name(), ".scene"), b)
		if err != nil {
			panic(err)
		}
		all = append(all, s)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].order < all[j].order })
	return all
})

// Named is the shipped scene with this id, or nil.
func Named(id string) *Scene {
	for _, s := range All() {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// HasSky says whether the scene has a sun or a moon, and so follows the time.
func (s *Scene) HasSky() bool { return s.has("sun") || s.has("moon") }

func (s *Scene) has(name string) bool {
	return slices.ContainsFunc(s.elements, func(e node) bool { return e.XMLName.Local == name })
}

// Colour is part i's colour in the look.
func (s *Scene) Colour(l Look, i int) string {
	if i < len(l.Colours) && hexRe.MatchString(l.Colours[i]) {
		return l.Colours[i]
	}
	return s.Colours[i].Value
}

var (
	hexRe  = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	slotRe = regexp.MustCompile(`^c\d$`)
)

// View is what of a scene's W × H picture is drawn: columns X0 to X1. Arc is where the sun and
// moon rise and set across the picture, in percent; zero keeps the scene's own. Small is for a
// thumbnail: thin lines are drawn fewer and stronger, so they still show. Bare leaves out the
// sun, moon and stars, for a picture that words lie on.
type View struct {
	W, H, X0, X1 int
	Arc          [2]float64
	Small, Bare  bool
	Tall         bool // a phone's values though the view is wide: all three of its pages
}

// Page is the view that fills a page. A page taller than wide, a phone's, shows the middle of
// a picture three pages wide, as dlauncher's home does; any other shows the whole picture.
// The sun and moon cross nearly the whole page.
func Page(w, h int) View {
	if w < h {
		return View{W: 3 * w, H: h, X0: w, X1: 2 * w, Arc: [2]float64{100./3 + 4, 200./3 - 4}}
	}
	return View{W: w, H: h, X1: w, Arc: [2]float64{12, 88}}
}

type badScene string

// Draw is the view of the scene, as RGBA bytes.
func (s *Scene) Draw(l Look, v View, dark bool, sky Sky) (px []byte, err error) {
	defer func() { err = bad(s, recover(), err) }()
	b := newBuilder(s, l, v, dark, sky)
	b.each(b.element)
	return render(b.out, v.H, v.X0, v.X1, b.seed, s.grain), nil
}

// bad is what a scene file has wrong, found while drawing it.
func bad(s *Scene, r any, err error) error {
	if r == nil {
		return err
	}
	if b, ok := r.(badScene); ok {
		return fmt.Errorf("scene %s: %s", s.ID, string(b))
	}
	panic(r)
}

type builder struct {
	s      *Scene
	w, h   int
	u      float64
	dark   bool
	sky    Sky
	seed   uint32
	page   string
	env    *gulal.Env
	pal    map[int]*gulal.Colour // by slot
	picked map[int]string        // the colours a person changed, by slot
	named  map[string]string
	rng    *rng
	t      float64
	out    []layer
	key    uint32
	arc    [2]float64
	small  bool
	bare   bool
	tall   bool     // a phone's page
	behind gradient // the sky, a colour a row
	fw, fh float64
	weigh  func(x, y float32) []float64 // the last mesh's (Describe)
}

// seed fixes every scene's noise, so a scene is the same picture everywhere. It is
// dlauncher's, whose drawings these are held to.
const seed = "dlauncher"

// hash is FNV-1a then murmur3's finaliser, as gulal's.
func hash(s string) uint32 {
	h := uint32(0x811c9dc5)
	for _, b := range []byte(s) {
		h = (h ^ uint32(b)) * 0x01000193
	}
	return fmix(h)
}

func newBuilder(s *Scene, l Look, v View, dark bool, sky Sky) *builder {
	w, h := v.W, v.H
	b := &builder{s: s, w: w, h: h, fw: float64(w), fh: float64(h), u: float64(h) / 100, dark: dark, sky: sky, arc: v.Arc, small: v.Small, bare: v.Bare, tall: v.Tall || v.X1-v.X0 < v.H*3/4, seed: hash(seed), page: "#ffffff", named: map[string]string{}}
	scheme := "light"
	if dark {
		scheme, b.page = "dark", "#1c1d20"
	}
	b.env = gulal.New(gulal.Options{Seed: seed, Scheme: scheme})
	b.pal, b.picked = map[int]*gulal.Colour{}, map[int]string{}
	for i, c := range s.Colours {
		hex := s.Colour(l, i)
		b.pal[c.slot] = b.env.Scene(1, gulal.SceneOptions{Picks: []string{hex}, Radiant: l.Strong, Soft: !l.Strong}).Colours[0]
		if hex != c.Value {
			b.picked[c.slot] = hex
		}
	}
	return b
}

// each calls do for every element that shows, as often as it repeats.
func (b *builder) each(do func(e *node)) {
	for k := range b.s.elements {
		e := b.s.elements[k].in(b.tall)
		if !b.shows(e.attr("when")) || b.bare && slices.Contains([]string{"sun", "moon", "stars"}, e.XMLName.Local) {
			continue
		}
		b.occurs(e, k, func() { do(e) })
	}
}

// occurs calls do as often as element k repeats, with its own random numbers.
func (b *builder) occurs(e *node, k int, do func()) {
	b.rng = newRng(b.seed*31 + uint32(k))
	n := 1
	if r := e.attr("repeat"); r != "" {
		n = int(b.num(r))
	}
	for i := range n {
		b.t = 0
		if n > 1 {
			b.t = float64(i) / float64(n-1)
		}
		b.key = uint32(k*1009 + i*77)
		do()
	}
}

func (b *builder) shows(when string) bool {
	for _, w := range strings.Fields(when) {
		ok := false
		switch w {
		case "day":
			ok = b.sky.Day()
		case "night":
			ok = !b.sky.Day()
		case "light":
			ok = !b.dark
		case "dark":
			ok = b.dark
		default:
			ok = b.num(w) > 0
		}
		if !ok {
			return false
		}
	}
	return true
}

func (b *builder) num(s string) float64 {
	v := strings.TrimSpace(s)
	if in, ok := strings.CutPrefix(v, "rand("); ok {
		x, y, _ := strings.Cut(strings.TrimSuffix(in, ")"), ",")
		lo, hi := b.num(x), b.num(y)
		return lo + (hi-lo)*b.rng.next()
	}
	if x, y, ok := strings.Cut(v, ".."); ok && x != "" {
		lo, hi := b.num(x), b.num(y)
		return lo + (hi-lo)*b.t
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil {
		return f
	}
	if f, ok := b.s.values[v]; ok {
		return f
	}
	panic(badScene("not a number: " + s))
}

func (b *builder) n(e *node, k string, d float64) float64 {
	if v := e.attr(k); v != "" {
		return b.num(v)
	}
	return d
}

func (b *builder) us(e *node, k string, d float64) float32 { return float32(b.n(e, k, d) * b.u) }
func (b *builder) x(e *node, k string, d float64) float32  { return float32(b.n(e, k, d) / 100 * b.fw) }
func (b *builder) y(e *node, k string, d float64) float32  { return float32(b.n(e, k, d) / 100 * b.fh) }

var colourRe = regexp.MustCompile(`^(c\d|#[0-9a-fA-F]{6})\s*(away\s+)?(.*?)(?:\s+from\s+(\S+))?$`)

// colour is a colour expression, as "#rrggbb".
func (b *builder) colour(s string) string {
	v := strings.TrimSpace(s)
	if in, ok := strings.CutPrefix(v, "mix("); ok {
		p := split(strings.TrimSuffix(in, ")"))
		if len(p) != 3 {
			panic(badScene("not a colour: " + s))
		}
		return gulal.Mix(b.colour(p[0]), b.colour(p[1]), b.num(p[2]))
	}
	if v == "page" {
		return b.page
	}
	if c, ok := b.named[v]; ok {
		return c
	}
	m := colourRe.FindStringSubmatch(v)
	if m == nil {
		panic(badScene("not a colour: " + s))
	}
	var c *gulal.Colour
	if m[1][0] == '#' {
		c = b.env.Adapt(m[1], gulal.AdaptOptions{Keep: true}) // its own hue and chroma
	} else {
		c = b.pal[int(m[1][1]-'0')]
	}
	if c == nil {
		panic(badScene("no colour " + m[1]))
	}
	steps := 0.0
	if m[3] != "" {
		steps = b.num(m[3])
	}
	if m[2] != "" && !b.dark { // away from the page: darker on light, lighter on dark
		steps = -steps
	}
	from := b.page
	if m[4] != "" {
		from = b.colour(m[4])
	}
	return c.Shade(math.Abs(steps), gulal.ShadeOptions{From: from, Up: steps > 0})
}

func split(s string) (parts []string) {
	depth, start := 0, 0
	for i, c := range s {
		switch {
		case c == '(':
			depth++
		case c == ')':
			depth--
		case c == ',' && depth == 0:
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	return append(parts, s[start:])
}

func (b *builder) element(e *node) {
	id := e.attr("id")
	switch name := e.XMLName.Local; name {
	case "sky":
		if id == "" {
			id = "sky"
		}
		top := b.colour(e.attr("top"))
		b.named[id+".top"] = top
		bottom := top
		if v := e.attr("bottom"); v != "" {
			bottom = b.colour(v)
		}
		at := b.n(e, "horizon", 100) / 100
		g := make(gradient, b.h)
		p, q := okOf(top), okOf(bottom)
		for y := range g {
			f := math.Min(1, (float64(y)+0.5)/b.fh/at)
			g[y] = p.mix(q, f*f*(3-2*f)).rgb()
		}
		b.out, b.behind = append(b.out, g), g
		b.named[id] = bottom
		return
	case "glow":
		c := okOf(b.colour(e.attr("fill"))).rgb()
		b.out = append(b.out, glow{b.x(e, "x", 50), b.y(e, "y", 50), b.us(e, "r", 20), c, float32(b.n(e, "strength", 0.5))})
	case "sun", "moon":
		b.body(e, name == "moon")
	case "stars":
		b.stars(e)
	case "ridge":
		b.ridge(e)
	case "circle", "half", "ellipse", "rect":
		b.shape(e, name)
	case "mesh":
		b.mesh(e)
	case "contours":
		b.contours(e)
	case "move": // over the picture, never in it (move.go)
	case "water":
		b.out = append(b.out, &water{under: append([]layer(nil), b.out...), y: b.y(e, "y", 60), c: okOf(b.colour(e.attr("fill"))).rgb(),
			tint: float32(b.n(e, "tint", 0.2)), ripple: float32(b.n(e, "ripple", 0.5)), u: float32(b.u), key: b.rng.key + b.key, w: b.w, h: b.h, squash: float32(b.n(e, "squash", 1))})
	case "aurora":
		b.aurora(e)
	case "trunks":
		b.trunks(e)
	case "palms":
		b.palms(e)
	default:
		panic(badScene("no element <" + name + ">"))
	}
	if v := e.attr("fill"); id != "" && v != "" {
		b.named[id] = b.colour(v)
	}
}

// body is the sun or moon on its arc: rising at low on the left, highest in the middle.
func (b *builder) body(e *node, moon bool) {
	at := b.sky.Sun
	if moon {
		at = b.sky.Moon
	}
	x0, x1 := b.n(e, "from", 30), b.n(e, "to", 70)
	if b.arc != [2]float64{} {
		x0, x1 = b.arc[0], b.arc[1]
	}
	low, high := b.n(e, "low", 60), b.n(e, "high", 20)
	r, light := b.us(e, "r", 4), float32(b.n(e, "glow", 0.4))
	c := okOf(b.colour(e.attr("fill"))).rgb()
	if at < 0 {
		return
	}
	x := float32((x0 + (x1-x0)*at) / 100 * b.fw)
	y := float32((low - (low-high)*math.Sin(math.Pi*at)) / 100 * b.fh)
	if hex := b.picked[int(e.attr("fill")[1]-'0')]; hex != "" && len(b.behind) > 0 {
		c = seen(okOf(hex), b.behind[min(len(b.behind)-1, max(0, int(y)))]).rgb()
	}
	disc := circle(x, y, r)
	if !moon {
		b.out = append(b.out, glow{x, y, r * 3, c, light}, shapes{{x0: x - r, y0: y - r, x1: x + r, y1: y + r, c: c, alpha: 1, soft: 0.6, sdf: disc}})
		return
	}
	// the lit part: the disc cut by the terminator, an ellipse whose width follows the phase
	k := float32(math.Cos(2 * math.Pi * b.sky.Phase)) // 1 new, 0 at the quarters, -1 full
	s := float32(1)                                   // waxing is lit on the right
	if b.sky.Phase >= 0.5 {
		s = -1
	}
	lit := func(px, py float32) float32 {
		dx, dy := px-x, py-y
		return max(disc(px, py), k*sqrt(max(0, r*r-dy*dy))-s*dx)
	}
	b.out = append(b.out, glow{x, y, r * 3, c, light * (1 - k) / 2}, shapes{
		{x0: x - r, y0: y - r, x1: x + r, y1: y + r, c: c, alpha: float32(b.n(e, "earthshine", 0.12)), soft: 0.6, sdf: disc},
		{x0: x - r, y0: y - r, x1: x + r, y1: y + r, c: c, alpha: 1, soft: 0.6, sdf: lit},
	})
}

func (b *builder) stars(e *node) {
	c := okOf(b.colour(e.attr("fill"))).rgb()
	y0, y1 := b.n(e, "top", 2), b.n(e, "bottom", 50)
	list := make(shapes, int(b.n(e, "count", 60)))
	for i := range list {
		x := float32(b.rng.next()) * float32(b.w)
		p, q := b.rng.next(), b.rng.next()
		y := float32(y0+(y1-y0)*p*q) / 100 * float32(b.h) // more stars higher up
		p, q = b.rng.next(), b.rng.next()
		r := float32(0.12+0.22*p*q) * float32(b.u)
		list[i] = shape{x0: x - r, y0: y - r, x1: x + r, y1: y + r, c: c, alpha: float32(0.35 + 0.65*b.rng.next()), soft: 0.5, sdf: circle(x, y, r)}
	}
	b.out = append(b.out, list)
}

func (b *builder) ridge(e *node) {
	base, amp, scale := b.y(e, "y", 70), b.us(e, "amp", 5), float64(b.us(e, "scale", 20))
	oct, gain, peaks := int(b.n(e, "octaves", 5)), b.n(e, "gain", 0.5), e.attr("peaks") == "true"
	swell, length := b.us(e, "swell", 0), b.us(e, "len", 60)
	ph := b.rng.next() * 2 * math.Pi
	k := b.rng.key + b.key
	top := make([]float32, b.w)
	line, mid := b.line(e), b.n(e, "at", 50)/100*b.fw
	for x := range top {
		nz := fbm(k, float64(x)/scale, oct, gain)
		if peaks {
			nz = 1 - math.Abs(nz*2-1)
		}
		base := base
		if line != nil {
			base = line((float64(x)-mid)/b.u) * float32(b.u)
		}
		top[x] = base - amp*float32((nz-0.5)*2) - swell*float32(math.Sin(float64(float32(x)/length*2)*math.Pi+ph))
	}
	if e.attr("puffs") == "true" { // cloud tops: heaps of round puffs, big in the middle of each heap
		b.puffs(top, b.u*b.n(e, "puff", 6), k)
	}
	fill := b.colour(e.attr("fill"))
	var round shapes
	if t := e.attr("trees"); t != "" {
		round = b.trees(e, top, t, okOf(fill).rgb())
	}
	to := e.attr("hazeTo")
	if to == "" {
		to = "sky"
	}
	low := gulal.Mix(fill, b.colour(to), b.n(e, "haze", 0))
	mist := float32(math.NaN())
	if v := e.attr("mist"); v != "" {
		mist = base + float32(b.num(v)*b.u)
	}
	var capTo []float32
	var snow rgbf
	if v := e.attr("snow"); v != "" {
		snow, capTo = okOf(b.colour(v)).rgb(), make([]float32, b.w)
		to := b.y(e, "snowTo", 40)
		for x := range capTo {
			nz := fbm(k+31, float64(x)/(2.2*b.u), 4, 0.55)
			capTo[x] = to + float32((math.Abs(nz*2-1)-0.3)*b.n(e, "snowRough", 9)*b.u)
		}
	}
	b.out = append(b.out, (&ridge{cap: snow, capTo: capTo, top: top, base: okOf(fill).rgb(), mist: okOf(low).rgb(), depth: b.us(e, "depth", 10),
		shadow: float32(b.n(e, "shadow", 0)), shadowLen: b.us(e, "shadowLen", 3), mistY: mist}).ready())
	if len(round) > 0 {
		b.out = append(b.out, round)
	}
}

// trees stand on a crest, cut into its line: pine cones, or round crowns on short trunks, in
// woods where the seed's noise passes cover.
func (b *builder) trees(e *node, top []float32, kind string, c rgbf) (list shapes) {
	crest := append([]float32(nil), top...)
	size, cover := b.us(e, "treeSize", 4), b.n(e, "cover", 0.5)
	k := b.rng.key + 4099
	w, u := float32(b.w), float32(b.u)
	gap := float32(0.9)
	if kind == "pine" {
		gap = 0.32
	}
	for x := float32(b.rng.next()) * size; x < w; {
		dense := fbm(k, float64(x)/float64(30*u), 3, 0.5)
		step := size * gap * (0.7 + 0.6*float32(b.rng.next()))
		if dense > 1-cover {
			th := size * (0.65 + 0.5*float32(b.rng.next()))
			y0 := crest[min(int(x), b.w-1)] + 0.6*u // rooted a little below the crest
			if kind == "pine" {
				hw := th * 0.24
				for px := max(0, int(x-hw)); px <= min(b.w-1, int(x+hw)); px++ {
					f := 1 - float32(math.Abs(float64(float32(px)-x)))/hw
					tier := float32(math.Mod(float64(f*3), 1)) // three tiers of branches
					top[px] = min(top[px], y0-th*(f*0.92+0.08*tier*f+0.04))
				}
			} else {
				r := th * 0.34
				cx, cy := x, y0-(th-2*r)-r
				a, l, g := circle(cx, cy, r), circle(cx-r*0.55, cy+r*0.25, r*0.7), circle(cx+r*0.55, cy+r*0.3, r*0.68)
				tw := max(1, r*0.12)
				list = append(list, shape{discs: [][3]float32{{cx, cy, r}, {cx - r*0.55, cy + r*0.25, r * 0.7}, {cx + r*0.55, cy + r*0.3, r * 0.68}},
					poly: [][2]float32{{cx - tw, cy}, {cx + tw, cy}, {cx + tw, y0}, {cx - tw, y0}},
					x0:   cx - r*1.3, y0: cy - r, x1: cx + r*1.3, y1: y0, c: c, alpha: 1, soft: 0.6, sdf: func(px, py float32) float32 {
						qx := max(px-cx, cx-px) - tw
						m := (y0 + cy) / 2
						qy := max(py-m, m-py) - (y0-cy)/2
						return min(a(px, py), l(px, py), g(px, py), max(qx, qy))
					}})
			}
		}
		x += step
	}
	return list
}

func (b *builder) shape(e *node, name string) {
	c := okOf(b.colour(e.attr("fill"))).rgb()
	a, soft := float32(b.n(e, "opacity", 1)), b.us(e, "soft", 0)+0.5
	var s shape
	switch name {
	case "circle", "half":
		x, y, r := b.x(e, "cx", 50), b.y(e, "cy", 50), b.us(e, "r", 10)
		d := circle(x, y, r)
		s = shape{x0: x - r, y0: y - r, x1: x + r, y1: y + r, c: c, alpha: a, soft: soft, sdf: d, discs: [][3]float32{{x, y, r}}}
		if name == "half" { // its flat side towards angle
			sin, cos := math.Sincos(b.n(e, "angle", 0) * math.Pi / 180)
			nx, ny := float32(cos), float32(sin)
			s.sdf = func(px, py float32) float32 { return max(d(px, py), (px-x)*nx+(py-y)*ny) }
			s.discs = nil
			s.poly = oval(x, y, r, r, b.n(e, "angle", 0)*math.Pi/180+math.Pi/2, math.Pi)
		}
	case "ellipse":
		x, y, rx, ry := b.x(e, "cx", 50), b.y(e, "cy", 50), b.us(e, "rx", 10), b.us(e, "ry", 5)
		one := circle(0, 0, 1)
		s = shape{x0: x - rx, y0: y - ry, x1: x + rx, y1: y + ry, c: c, alpha: a, soft: soft, sdf: func(px, py float32) float32 {
			return one((px-x)/rx, (py-y)/ry) * min(rx, ry)
		}, poly: oval(x, y, rx, ry, 0, 2*math.Pi)}
	case "rect":
		x, y, w, h, r := b.x(e, "x", 0), b.y(e, "y", 0), b.us(e, "width", 10), b.us(e, "height", 10), b.us(e, "rx", 0)
		cx, cy := x+w/2, y+h/2
		s = shape{x0: x, y0: y, x1: x + w, y1: y + h, c: c, alpha: a, soft: soft, sdf: func(px, py float32) float32 {
			qx, qy := max(px-cx, cx-px)-w/2+r, max(py-cy, cy-py)-h/2+r
			ox, oy := max(qx, 0), max(qy, 0)
			return sqrt(ox*ox+oy*oy) + min(max(qx, qy), 0) - r
		}}
		for k, at := range [4][2]float32{{x + w - r, y + h - r}, {x + r, y + h - r}, {x + r, y + r}, {x + w - r, y + r}} {
			s.poly = append(s.poly, oval(at[0], at[1], r, r, float64(k)*math.Pi/2, math.Pi/2)...)
		}
	}
	b.out = append(b.out, shapes{s})
}

func (b *builder) mesh(e *node) {
	wash := okOf(b.colour(e.attr("fill")))
	if f := e.attr("fill"); !b.dark && len(f) > 1 && b.picked[int(f[1]-'0')] != "" {
		// near white a colour a person picked hardly shows: twice as strong, still the palest
		wash.a, wash.b = wash.a*2, wash.b*2
	}
	base := wash.rgb()
	type blob struct {
		x, y, r, a float32
		c          rgbf
	}
	var blobs []blob
	for i := range e.Kids {
		k := &e.Kids[i]
		blobs = append(blobs, blob{b.x(k, "x", 50), b.y(k, "y", 50), b.us(k, "r", 30), float32(b.n(k, "strength", 0.85)), okOf(b.colour(k.attr("fill"))).rgb()})
	}
	key, warp, sc := b.rng.key+b.key, float64(b.us(e, "warp", 24)), 30*b.u
	b.weigh = func(x, y float32) []float64 { // each blob's share of the colour at a point, the wash's the rest
		px, py := float64(x)/sc, float64(y)/sc
		wx := x + float32((fbm2(key, px, py, 2)-0.5)*warp)
		wy := y + float32((fbm2(key+7, px, py, 2)-0.5)*warp)
		w := make([]float64, len(blobs))
		for i, l := range blobs {
			dx, dy := wx-l.x, wy-l.y
			a := float64(l.a) * math.Exp(-float64((dx*dx+dy*dy)/(l.r*l.r)))
			for j := range i {
				w[j] *= 1 - a
			}
			w[i] = a
		}
		return w
	}
	b.out = append(b.out, newField(b.w, b.h, 8, func(x, y float32) rgbf {
		c := base
		px, py := float64(x)/sc, float64(y)/sc
		wx := x + float32((fbm2(key, px, py, 2)-0.5)*warp)
		wy := y + float32((fbm2(key+7, px, py, 2)-0.5)*warp)
		for _, l := range blobs {
			dx, dy := wx-l.x, wy-l.y
			put(c[:], l.c, l.a*float32(math.Exp(-float64((dx*dx+dy*dy)/(l.r*l.r)))))
		}
		return c
	}))
}

func (b *builder) contours(e *node) {
	k, sc := b.rng.key+b.key, float64(b.us(e, "scale", 40))
	const step = 3
	l := &contours{step: step, gw: b.w/step + 2, width: b.us(e, "width", 0.12), alpha: float32(b.n(e, "opacity", 0.5)), c: okOf(b.colour(e.attr("fill"))).rgb()}
	levels := float32(b.n(e, "levels", 11))
	if b.small {
		levels, l.width, l.alpha = levels*0.6, 1.5, 0.9
	}
	l.g = make([]float32, l.gw*(b.h/step+2))
	for i := range l.g {
		x, y := float64(i%l.gw*step)/sc, float64(i/l.gw*step)/sc
		wx, wy := x+0.35*perlin2(k+5, x*0.7, y*0.7), y+0.35*perlin2(k+6, x*0.7, y*0.7)
		l.g[i] = float32(perlin2(k, wx, wy)*0.75+perlin2(k+1, (wx*0.8-wy*0.6)*2.1, (wx*0.6+wy*0.8)*2.1)*0.25) * levels
	}
	b.out = append(b.out, l)
}

func (b *builder) puffs(top []float32, size float64, k uint32) {
	was := append([]float32(nil), top...)
	r := newRng(k)
	for x := -size; x < b.fw+size; {
		heap := math.Max(0, fbm(k+7, x/(size*7), 2, 0.4)-0.3) * 2.2
		rad := size * (0.3 + heap*(0.6+0.5*r.next()))
		cx, cy := x, float64(was[min(b.w-1, max(0, int(x)))])-heap*size*0.9*r.next()
		for px := max(0, int(cx-rad)); px <= min(b.w-1, int(cx+rad)); px++ {
			d := float64(px) - cx
			top[px] = min(top[px], float32(cy-math.Sqrt(math.Max(0, rad*rad-d*d))))
		}
		x += rad * (0.45 + 0.5*r.next())
	}
}

// line is a skyline drawn by hand: points x,y with x in u from at and y in u from the top,
// joined by a smooth curve, or straight lines with join="straight". Past its ends it goes on level.
func (b *builder) line(e *node) func(x float64) float32 {
	v := e.attr("line")
	if v == "" {
		return nil
	}
	var xs, ys []float64
	for _, p := range strings.Fields(v) {
		x, y, _ := strings.Cut(p, ",")
		xs, ys = append(xs, b.num(x)), append(ys, b.num(y))
	}
	straight := e.attr("join") == "straight"
	return func(x float64) float32 {
		if x <= xs[0] {
			return float32(ys[0])
		}
		for i := 1; i < len(xs); i++ {
			if x <= xs[i] {
				f := (x - xs[i-1]) / (xs[i] - xs[i-1])
				if !straight {
					f = f * f * (3 - 2*f)
				}
				return float32(ys[i-1] + (ys[i]-ys[i-1])*f)
			}
		}
		return float32(ys[len(ys)-1])
	}
}

func (b *builder) aurora(e *node) {
	n := int(b.n(e, "curtains", 3))
	l := &aurora{tall: b.us(e, "tall", 34), a: float32(b.n(e, "strength", 0.6))}
	p, q := okOf(b.colour(e.attr("fill"))), okOf(b.colour(e.attr("to")))
	y := b.y(e, "y", 40)
	for k := range n {
		key := b.rng.key + b.key + uint32(k)*97
		foot, light := make([]float32, b.w), make([]float32, b.w)
		for x := range foot {
			fx := float64(x) / b.u
			foot[x] = y - float32(k)*l.tall*0.28 - float32((fbm(key, fx/44, 2, 0.4)-0.5)*46*b.u)
			streak := 0.55 + 0.45*fbm(key+5, fx/1.6, 3, 0.6)
			part := float64(smooth(0.36, 0.62, float32(fbm(key+11, fx/36, 2, 0.4))))
			light[x] = float32(streak * part)
		}
		l.foot, l.light = append(l.foot, foot), append(l.light, light)
		f := 0.0
		if n > 1 {
			f = float64(k) / float64(n-1)
		}
		l.c = append(l.c, p.mix(q, f*f).rgb())
	}
	b.out = append(b.out, l)
}

// trunks are birches: tall stems leaning a little, with short dark marks on the bark.
func (b *builder) trunks(e *node) {
	c, mark := okOf(b.colour(e.attr("fill"))).rgb(), okOf(b.colour(e.attr("marks"))).rgb()
	gap, wide, foot := b.us(e, "gap", 14), b.us(e, "width", 2), b.y(e, "y", 90)
	var list shapes
	for x := float32(b.rng.next()) * gap; x < float32(b.w)+gap; x += gap * (0.5 + float32(b.rng.next())) {
		w, lean, bend := wide*(0.7+0.6*float32(b.rng.next())), (float32(b.rng.next())-0.5)*0.12, (float32(b.rng.next())-0.5)*0.05
		y1, x := foot+float32(b.rng.next())*3*float32(b.u), x
		at := func(py float32) (float32, float32) {
			t := (y1 - py) / float32(b.h)
			return x + (lean*t+bend*float32(math.Sin(float64(t)*5)))*float32(b.h), w * (0.5 - 0.22*t)
		}
		reach := float32(b.h)*0.16 + w
		list = append(list, shape{x0: x - reach, y0: 0, x1: x + reach, y1: y1, c: c, alpha: 1, soft: 0.6, sdf: func(px, py float32) float32 {
			cx, hw := at(py)
			return max(max(px-cx, cx-px)-hw, py-y1)
		}, poly: ribbon(0, y1, 40, func(py float32) (float32, float32) {
			cx, hw := at(py)
			return cx - hw, cx + hw
		})})
		if a := float32(b.n(e, "bark", 0.7)); a > 0 {
			for y := float32(b.rng.next()) * 4 * float32(b.u); y < y1; y += (1.5 + 7*float32(b.rng.next()*b.rng.next())) * float32(b.u) {
				cx, hw := at(y)
				side := float32(1)
				if b.rng.next() < 0.5 {
					side = -1
				}
				long, thick := hw*(0.5+1.1*float32(b.rng.next())), max(0.5, w*0.07*(0.6+float32(b.rng.next())))
				ex := cx + side*hw
				y := y
				list = append(list, shape{x0: cx - hw, y0: y - thick*2, x1: cx + hw, y1: y + thick*2, c: mark, alpha: a, soft: 0.6, sdf: func(px, py float32) float32 {
					m, k := at(py)
					in := max(px-m, m-px) - k
					qx, qy := (px-ex)/long, (py-y)/thick
					return max(in, (sqrt(qx*qx+qy*qy)-1)*thick)
				}, poly: ribbon(y-thick, y+thick, 8, func(py float32) (float32, float32) {
					m, k := at(py)
					q := (py - y) / thick
					half := long * sqrt(max(0, 1-q*q))
					l := clamp(ex-half, m-k, m+k)
					return l, clamp(ex+half, l, m+k)
				})})
			}
		}
	}
	b.out = append(b.out, list)
}

// palms lean over from their feet on the line y: a curved stem and a crown of drooping fronds.
func (b *builder) palms(e *node) {
	c := okOf(b.colour(e.attr("fill"))).rgb()
	u := float32(b.u)
	var list shapes
	for _, v := range strings.Fields(e.attr("stand")) { // each at,height,lean
		p := split(v)
		x, tall, lean := float32(b.num(p[0])/100*b.fw), float32(b.num(p[1]))*u, float32(b.num(p[2]))
		y0 := b.y(e, "y", 70)
		hx, hy := x+lean*tall, y0-tall
		list = append(list, shape{x0: min(x, hx) - u, y0: hy, x1: max(x, hx) + u, y1: y0, c: c, alpha: 1, soft: 0.6, sdf: func(px, py float32) float32 {
			t := clamp((y0-py)/tall, 0, 1)
			cx := x + lean*tall*t*t
			return max(max(px-cx, cx-px)-tall*(0.022-0.011*t), max(py-y0, hy-py))
		}, poly: ribbon(hy, y0, 12, func(py float32) (float32, float32) {
			t := (y0 - py) / tall
			cx, hw := x+lean*tall*t*t, tall*(0.022-0.011*t)
			return cx - hw, cx + hw
		})})
		n := 9
		for i := range n {
			ang := float64(i)/float64(n)*2*math.Pi + b.rng.next()*0.4
			long := tall * (0.42 + 0.12*float32(b.rng.next()))
			dx, dy := float32(math.Cos(ang))*long, float32(math.Sin(ang))*long*0.55-long*0.16
			droop := long * 0.62
			const seg = 9
			var pts [seg + 1][2]float32
			for j := range pts {
				t := float32(j) / seg
				pts[j] = [2]float32{hx + dx*t, hy + dy*t + droop*t*t}
			}
			list = append(list, shape{x0: hx - long*1.1, y0: hy - long, x1: hx + long*1.1, y1: hy + long*1.6, c: c, alpha: 1, soft: 0.6, sdf: func(px, py float32) float32 {
				best := float32(1e9)
				for j := range seg {
					a, q := pts[j], pts[j+1]
					vx, vy := q[0]-a[0], q[1]-a[1]
					t := clamp(((px-a[0])*vx+(py-a[1])*vy)/(vx*vx+vy*vy+1e-6), 0, 1)
					ex, ey := px-a[0]-vx*t, py-a[1]-vy*t
					s := (float32(j) + t) / seg
					wide := long * 0.085 * sqrt(s*4+0.05) * (1 - s) * (0.55 + 0.45*clamp(ey/(long*0.03)+0.5, 0, 1))
					best = min(best, sqrt(ex*ex+ey*ey)-wide)
				}
				return best
			}, poly: frond(pts[:], long)})
		}
	}
	b.out = append(b.out, list)
}
