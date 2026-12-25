package sature

import (
	"math"
	"testing"
)

const play = 12.0

func moves(t testing.TB, s *Scene, v View, dark bool, sky Sky, from float64) []Move {
	t.Helper()
	m, err := s.Play(Look{}, v, dark, sky, from, play)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func (m Move) at(t float64) Frame {
	for i := 1; i < len(m.Frames); i++ {
		a, b := m.Frames[i-1], m.Frames[i]
		if t <= b.At && b.At > a.At {
			k := (t - a.At) / (b.At - a.At)
			return Frame{X: a.X + k*(b.X-a.X), Y: a.Y + k*(b.Y-a.Y), Opacity: a.Opacity + k*(b.Opacity-a.Opacity)}
		}
	}
	return m.Frames[len(m.Frames)-1]
}

// Every play runs from its start to its end in order, inside sane bounds, and only what may
// rest is still there when it stops.
func TestPlays(t *testing.T) {
	any := false
	for _, s := range All() {
		for _, v := range []View{Page(1280, 800), Page(412, 800)} {
			for _, dark := range []bool{false, true} {
				for _, sky := range []Sky{noon, night} {
					list := moves(t, s, v, dark, sky, 0)
					any = any || len(list) > 0
					if len(list) > 0 && !s.Moves() {
						t.Errorf("%s moves, and says it doesn't", s.ID)
					}
					if len(list) == 0 && s.Moves() {
						t.Errorf("%s says it moves, and nothing does: dark %v, hour %v", s.ID, dark, sky.Hour)
					}
					for i, m := range list {
						first, last := m.Frames[0], m.Frames[len(m.Frames)-1]
						if len(m.Pix) != m.W*m.H*4 || first.At != 0 || math.Abs(last.At-1) > 1e-9 {
							t.Errorf("%s, move %d: %d bytes for %d × %d, from %v to %v", s.ID, i, len(m.Pix), m.W, m.H, first.At, last.At)
						}
						if !m.Stay && last.Opacity > 0.001 {
							t.Errorf("%s, move %d: %.2f of it is left at rest", s.ID, i, last.Opacity)
						}
						for k, f := range m.Frames {
							if f.Opacity < 0 || f.Opacity > 1 || math.IsNaN(f.X+f.Y+f.Turn+f.Flap) || k > 0 && f.At < m.Frames[k-1].At {
								t.Errorf("%s, move %d, frame %d: %+v", s.ID, i, k, f)
							}
						}
					}
				}
			}
		}
	}
	if !any {
		t.Error("nothing moves")
	}
}

// What rests goes on from there: the next play starts where the last one stopped.
func TestPlayGoesOn(t *testing.T) {
	for _, s := range All() {
		v := Page(1280, 800)
		a, b := moves(t, s, v, false, noon, 0), moves(t, s, v, false, noon, Advance(play))
		for i := range a {
			if !a[i].Stay {
				continue
			}
			p, q := a[i].at(1), b[i].at(0)
			if math.Abs(p.X-q.X) > 0.5 || math.Abs(p.Y-q.Y) > 0.5 {
				t.Errorf("%s, move %d: rests at %.1f, %.1f and starts at %.1f, %.1f", s.ID, i, p.X, p.Y, q.X, q.Y)
			}
		}
	}
}

// A piece that goes round jumps back only while it is off the page.
func TestJumpsAreUnseen(t *testing.T) {
	for _, s := range All() {
		for _, v := range []View{Page(1280, 800), Page(412, 800)} {
			page := float64(v.X1 - v.X0)
			for from := 0.0; from < 130; from += Advance(play) {
				for i, m := range moves(t, s, v, false, noon, from) {
					for k := 1; k < len(m.Frames); k++ {
						a, b := m.Frames[k-1], m.Frames[k]
						if math.Abs(a.X-b.X) < page/2 && math.Abs(a.Y-b.Y) < float64(v.H)/2 {
							continue
						}
						for _, f := range []Frame{a, b} {
							if f.Opacity > 0.01 && f.X+m.Wide > 1 && f.X < page-1 && f.Y+m.High > 1 && f.Y < float64(v.H)-1 {
								t.Errorf("%s from %v, move %d jumps in sight: %+v to %+v", s.ID, from, i, a, b)
							}
						}
					}
				}
			}
		}
	}
}

// The still picture never has a moving part in it.
func TestMoveIsNotDrawn(t *testing.T) {
	const sky = `<scene><colour slot="c0" label="Sky" value="#4466aa"/><sky top="c0 -3" bottom="c0 +3"/>`
	with, err := Parse("with", []byte(sky+`<move shape="cloud" fill="c0 +5"/></scene>`))
	if err != nil {
		t.Fatal(err)
	}
	without, _ := Parse("with", []byte(sky+`</scene>`))
	a, b := draw(t, with, Look{}, Page(80, 50), false, noon), draw(t, without, Look{}, Page(80, 50), false, noon)
	if string(a) != string(b) || !with.Moves() || without.Moves() {
		t.Error("the moving cloud changed the picture")
	}
	odd, _ := Parse("odd", []byte(sky+`<move shape="submarine" fill="c0 +5"/></scene>`))
	if _, err := odd.Play(Look{}, Page(80, 50), false, noon, 0, play); err == nil {
		t.Error("a submarine moved")
	}
}
