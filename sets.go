package sature

// Set is a ready-made look: a colour for each part, five at most, a scene taking as many as it
// has. For a landscape they are the sky, the land, the sun, the moon and one more.
type Set struct {
	Colours []string
	Strong  bool
}

// Look is the set on the scene.
func (t Set) Look(s *Scene) Look {
	return Look{Colours: t.Colours[:min(len(t.Colours), len(s.Colours))], Strong: t.Strong}
}

// The first six, by hue and strength.
var first = [6][5][2]float64{
	{{20, .06}, {290, .05}, {70, .1}, {90, .04}, {250, .05}},
	{{230, .05}, {190, .05}, {80, .09}, {240, .03}, {290, .05}},
	{{165, .05}, {150, .07}, {60, .1}, {110, .05}, {200, .05}},
	{{45, .13}, {345, .12}, {80, .16}, {20, .08}, {300, .12}},
	{{225, .12}, {172, .12}, {60, .15}, {200, .07}, {260, .12}},
	{{300, .12}, {262, .13}, {40, .14}, {335, .08}, {350, .13}},
}

// Sets are six ready-made looks, three soft and then three strong: round 0 the first six, and
// each round after it six more, always the same for a round. Those follow the first six's
// pattern: the land near the sky on the wheel, a warm sun, a pale moon. The skies of a round are
// 48° apart, and none is in the yellows, which turn olive in the dark.
func Sets(round int) []Set {
	sets := make([]Set, 0, 6)
	r := newRng(uint32(round))
	turn := r.next()
	for i := range 6 {
		set := first[i]
		if round != 0 {
			// a sky in each sixth of the hues but the yellows, from 140° round to 70°, soft and
			// strong in turn
			const from, span = 140.0, 290.0 / 6
			at := float64(i%3*2 + i/3)
			sky := from + span*(at+0.5+(turn-0.5)*0.35)
			side := 1.0
			if r.next() < 0.5 {
				side = -1
			}
			near := func(lo, hi float64) float64 { return sky + side*(lo+(hi-lo)*r.next()) }
			set = [5][2]float64{{sky, .055}, {near(35, 65), .055}, {40 + 40*r.next(), .1}, {near(-25, 25), .035}, {near(-60, -30), .05}}
			if i >= 3 {
				set[0][1], set[1][1], set[2][1], set[3][1], set[4][1] = .12, .12, .15, .075, .12
			}
		}
		one := Set{Strong: i >= 3}
		for _, c := range set {
			one.Colours = append(one.Colours, Hex(0.64, c[1], c[0]))
		}
		sets = append(sets, one)
	}
	return sets
}

// Swatches are the look's colours as a picker shows them, one for each part: about the tones the
// scene paints them in, but in the dark lighter than the scene's, which are nearly black there.
func (s *Scene) Swatches(l Look, dark bool) []string {
	tones := [][2]float64{{.95, .34}, {.84, .5}, {.84, .5}, {.84, .5}, {.84, .5}}
	if s.has("sun") { // its parts are the sky, the land, the sun, the moon and one more
		tones = [][2]float64{{.88, .45}, {.73, .36}, {.84, .8}, {.93, .93}, {.84, .5}}
	}
	list := make([]string, len(s.Colours))
	for i := range list {
		c := okOf(s.Colour(l, i))
		c.L = tones[i][0]
		if dark {
			c.L = tones[i][1]
		}
		list[i] = hexOf(c.rgb())
	}
	return list
}
