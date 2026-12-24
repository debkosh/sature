package sature

import (
	"encoding/base64"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

var pages = map[string]View{"wide": Page(800, 500), "phone": Pages3(231, 500)}

// Every scene has a drawing, all of it finite and its shares whole.
func TestEverySceneIsDescribed(t *testing.T) {
	for _, s := range All() {
		for name, v := range pages {
			d, err := s.Describe(v)
			if err != nil {
				t.Fatal(err)
			}
			if len(d.Steps) == 0 || len(d.Colours) != len(s.Colours) {
				t.Errorf("%s %s: %d steps, %d colours", s.ID, name, len(d.Steps), len(d.Colours))
			}
			if _, err := json.Marshal(d); err != nil { // fails on a NaN or an infinity
				t.Errorf("%s %s: %v", s.ID, name, err)
			}
			for i, p := range d.Steps {
				for _, line := range append(p.Shapes, p.Points) {
					for _, q := range line {
						if math.Abs(q[0]) > d.Wide*2 || math.Abs(q[1]) > 300 {
							t.Fatalf("%s %s: step %d, %s, has a point at %v", s.ID, name, i, p.Do, q)
						}
					}
				}
				for _, b := range p.Shares {
					if px, err := base64.StdEncoding.DecodeString(b); err != nil || len(px)%p.Cols != 0 || float64(p.Cols-1)*p.Cell < d.Wide || float64(len(px)/p.Cols-1)*p.Cell < 100 {
						t.Errorf("%s %s: a patch of %d shares in rows of %d doesn't cover the page: %v", s.ID, name, len(px), p.Cols, err)
					}
				}
			}
		}
	}
}

// A step's rules give the very colours the scene is drawn in, whatever a person picked.
func TestADrawingsRulesGiveTheScenesColours(t *testing.T) {
	odd := []string{"#c05a3a", "#3a8f5a", "#7a4fc0", "#d0a030", "#3080b0", "#b03070"}
	for _, s := range All() {
		for _, dark := range []bool{false, true} {
			for _, look := range []Look{{}, {Colours: odd[:len(s.Colours)]}, {Colours: odd[:len(s.Colours)], Strong: true}} {
				b := newBuilder(s, look, pages["wide"], dark, Sky{Sun: 0.5, Moon: 0.5, Phase: 0.5})
				for k := range s.elements {
					e := s.elements[k].in(false)
					if e.XMLName.Local == "move" {
						continue
					}
					b.occurs(e, k, func() {
						b.element(e)
						for _, a := range e.Attrs {
							switch a.Name.Local {
							case "fill", "bottom", "top", "marks", "snow", "hazeTo":
								if !strings.ContainsAny(a.Value, "c#") {
									continue
								}
								if want, got := b.colour(a.Value), b.colour(b.rule(a.Value)); want != got {
									t.Errorf("%s: %q is %s, but its rule %q gives %s", s.ID, a.Value, want, b.rule(a.Value), got)
								}
							}
						}
					})
				}
			}
		}
	}
}

// Describing leaves the scene as it was: it tries each option's values on a copy.
func TestDescribingChangesNothing(t *testing.T) {
	s := Named("ranges")
	was := s.values["ridges"]
	d, err := s.Describe(pages["wide"])
	if err != nil || s.values["ridges"] != was {
		t.Errorf("ridges is %v, was %v: %v", s.values["ridges"], was, err)
	}
	count := map[float64]int{}
	for _, p := range d.Steps {
		if v, ok := p.With["ridges"]; ok {
			count[v]++
		}
	}
	for v := 3; v <= 6; v++ {
		if count[float64(v)] != v {
			t.Errorf("with %d ranges the drawing has %d", v, count[float64(v)])
		}
	}
}
