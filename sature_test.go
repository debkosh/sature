package sature

import (
	"bytes"
	"image"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var (
	zone  = time.FixedZone("IST", 19800)
	noon  = SkyAt(time.Date(2026, 12, 10, 12, 0, 0, 0, zone))
	night = SkyAt(time.Date(2026, 12, 16, 21, 0, 0, 0, zone))
)

func draw(t testing.TB, s *Scene, l Look, v View, dark bool, sky Sky) []byte {
	t.Helper()
	px, err := s.Draw(l, v, dark, sky)
	if err != nil {
		t.Fatal(err)
	}
	return px
}

// Each of dlauncher's nine scenes is its own drawing of it (testdata, its Painter's at 162 × 117), to 1 of
// 255 a channel.
func TestAsDlauncherDraws(t *testing.T) {
	refs, _ := filepath.Glob("testdata/*.png")
	if len(refs) != 2*9 {
		t.Fatalf("%d pictures for dlauncher's nine scenes", len(refs))
	}
	for _, ref := range refs {
		f, err := os.Open(ref)
		if err != nil {
			t.Fatal(err)
		}
		want, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimSuffix(filepath.Base(ref), ".png")
		id, _, _ := strings.Cut(name, "-")
		sky, dark := noon, strings.HasSuffix(name, "dark")
		if dark {
			sky = night
		}
		got := draw(t, Named(id), Look{}, View{W: 162, H: 117, X1: 162}, dark, sky)
		most := 0
		for y := range 117 {
			for x := range 162 {
				r, g, b, _ := want.At(x, y).RGBA()
				for c, v := range []uint32{r, g, b} {
					d := int(got[(y*162+x)*4+c]) - int(v>>8)
					most = max(most, d, -d)
				}
			}
		}
		if most > 1 {
			t.Errorf("%s: a channel is %d off", name, most)
		}
	}
}

// Each colour a scene offers changes its picture, by day or by night, light and dark.
func TestEveryColourShows(t *testing.T) {
	v := Page(270, 195)
	for _, s := range All() {
		for i, c := range s.Colours {
			for _, dark := range []bool{false, true} {
				l := Look{Colours: make([]string, len(s.Colours))}
				o := okOf(c.Value)
				l.Colours[i] = hexOf(ok{o.L, -o.a, -o.b}.rgb()) // the opposite hue
				most := 0
				for _, sky := range []Sky{noon, night} {
					a, b := draw(t, s, Look{}, v, dark, sky), draw(t, s, l, v, dark, sky)
					for k := range a {
						most = max(most, int(a[k])-int(b[k]), int(b[k])-int(a[k]))
					}
				}
				if most < 12 {
					t.Errorf("%s, %s, dark %v: at most %d of 255 changed", s.ID, c.Label, dark, most)
				}
			}
		}
	}
}

// A sun of a picked colour stands out from the sky, whatever both are.
func TestPickedSunIsSeen(t *testing.T) {
	for sun := 0.0; sun < 360; sun += 15 {
		for sky := 0.0; sky < 360; sky += 15 {
			for _, L := range []float64{.2, .3, .84, .93} {
				behind := okOf(Hex(L, .07, sky)).rgb()
				if d := seen(okOf(Hex(.64, .12, sun)), behind).distance(okOf(hexOf(behind))); d < .12 {
					t.Errorf("sun %v° on sky %v° at %v: only %.3f apart", sun, sky, L, d)
				}
			}
		}
	}
}

// A part of the picture is the same pixels as the whole.
func TestPart(t *testing.T) {
	for _, s := range All() {
		whole := draw(t, s, Look{}, View{W: 600, H: 200, X1: 600}, true, night)
		part := draw(t, s, Look{}, View{W: 600, H: 200, X0: 200, X1: 400}, true, night)
		for y := range 200 {
			if !bytes.Equal(part[y*800:y*800+800], whole[y*2400+800:y*2400+1600]) {
				t.Fatalf("%s: row %d differs", s.ID, y)
			}
		}
	}
}

func TestPageSizes(t *testing.T) {
	for _, z := range [][2]int{{1, 1}, {360, 676}, {2560, 400}, {66, 44}} {
		for _, s := range All() {
			if px := draw(t, s, Look{}, Page(z[0], z[1]), false, noon); len(px) != z[0]*z[1]*4 {
				t.Errorf("%s at %v: %d bytes", s.ID, z, len(px))
			}
		}
	}
}

func TestSky(t *testing.T) {
	full := SkyAt(time.Date(2026, 12, 24, 1, 28, 0, 0, time.UTC)) // a full moon
	if math.Abs(full.Phase-.5) > .03 {
		t.Errorf("full moon: phase %v", full.Phase)
	}
	if !noon.Day() || math.Abs(noon.Sun-.5) > .01 || noon.Moon >= 0 {
		t.Errorf("noon: %+v", noon)
	}
	if night.Day() || night.Moon < 0 || night.Moon > .5 {
		t.Errorf("nine at night: %+v", night)
	}
	june := SkyAt(time.Date(2026, 6, 21, 12, 0, 0, 0, zone))
	if june.Sunrise >= noon.Sunrise {
		t.Error("June's sun rises no earlier than December's")
	}
}

func TestSets(t *testing.T) {
	seen := map[string]bool{}
	for round := range 20 {
		sets := Sets(round)
		if len(sets) != 6 {
			t.Fatal(len(sets))
		}
		for i, one := range sets {
			if one.Strong != (i >= 3) || len(one.Colours) != 5 || seen[strings.Join(one.Colours, " ")] {
				t.Errorf("round %d, set %d: %+v", round, i, one)
			}
			seen[strings.Join(one.Colours, " ")] = true
			for _, s := range All() {
				l := one.Look(s)
				if len(l.Colours) != len(s.Colours) || len(s.Swatches(l, true)) != len(s.Colours) {
					t.Errorf("%s: %+v", s.ID, l)
				}
			}
		}
	}
}

func TestBadScene(t *testing.T) {
	for _, bad := range []string{`<scene`, `<scene><blob/></scene>`, `<scene><sky top="c0 -3"/></scene>`, `<scene><sky top="red"/></scene>`,
		`<scene><colour slot="c0" label="Sky" value="blue"/></scene>`, `<scene><colour slot="sky" label="Sky" value="#0000ff"/></scene>`} {
		s, err := Parse("bad", []byte(bad))
		if err == nil {
			_, err = s.Draw(Look{}, Page(20, 10), false, noon)
		}
		if err == nil {
			t.Errorf("%s: drawn", bad)
		}
	}
}

// A sun with no sky behind it still draws in a picked colour.
func TestSunWithoutSky(t *testing.T) {
	s, err := Parse("bare", []byte(`<scene><colour slot="c0" label="Sun" value="#ffcc00"/><sun fill="c0 -2"/></scene>`))
	if err != nil {
		t.Fatal(err)
	}
	draw(t, s, Look{Colours: []string{"#ff0000"}}, Page(40, 30), false, noon)
}

func BenchmarkDraw(b *testing.B) {
	for b.Loop() {
		draw(b, Named("ranges"), Look{}, Page(1440, 850), true, night)
	}
}

// A thumbnail's lines show: Contours, small, has pixels well apart in lightness.
func TestThumbnailLinesShow(t *testing.T) {
	v := Page(132, 88)
	v.Small = true
	for _, dark := range []bool{false, true} {
		px := draw(t, Named("contours"), Look{}, v, dark, noon)
		n := 0
		for x := 4; x < len(px); x += 4 {
			if d := int(px[x+1]) - int(px[x-3]); d > 12 || d < -12 {
				n++
			}
		}
		if n < 300 {
			t.Errorf("dark %v: only %d edges", dark, n)
		}
	}
}

// Aurora has a moon and no sun: it follows the time all the same.
func TestAMoonAloneIsASky(t *testing.T) {
	if s := Named("aurora"); s == nil || !s.HasSky() {
		t.Fatal("Aurora has no sky")
	}
}

// A bare picture is the scene with no sun, moon or stars, and the rest where it was: the same
// whatever the hour, and in light, with the sun down, the scene's own to a pixel.
func TestBare(t *testing.T) {
	v := Page(160, 100)
	draw := func(s *Scene, v View, dark bool, sky Sky) string {
		px, err := s.Draw(Look{}, v, dark, sky)
		if err != nil {
			t.Fatal(err)
		}
		return string(px)
	}
	none, noon, night := Sky{Sun: -1, Moon: -1}, Sky{Sun: .5, Moon: -1, Phase: .5}, Sky{Sun: -1, Moon: .5, Phase: .5}
	for _, s := range All() {
		bare := v
		bare.Bare = true
		for _, dark := range []bool{false, true} {
			if draw(s, bare, dark, noon) != draw(s, bare, dark, night) {
				t.Errorf("%s, dark %v: a bare picture changes with the hour", s.ID, dark)
			}
		}
		if draw(s, bare, false, noon) != draw(s, v, false, none) {
			t.Errorf("%s: a bare picture is not the scene's", s.ID)
		}
	}
	bare := v
	bare.Bare = true
	if s := Named("ranges"); draw(s, v, true, none) == draw(s, bare, true, none) {
		t.Error("the stars stay")
	}
}
