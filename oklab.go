package sature

import (
	"math"
	"strconv"
)

// ok is a colour in OKLab.
type ok struct{ L, a, b float64 }

func okOf(hex string) ok {
	v, _ := strconv.ParseUint(hex[1:], 16, 32)
	lin := func(c uint64) float64 {
		x := float64(c&0xff) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	r, g, b := lin(v>>16), lin(v>>8), lin(v)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return ok{
		0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

func (p ok) mix(q ok, t float64) ok {
	return ok{p.L + (q.L-p.L)*t, p.a + (q.a-p.a)*t, p.b + (q.b-p.b)*t}
}

func (p ok) linear(k float64) [3]float64 {
	a, b := p.a*k, p.b*k
	l := p.L + 0.3963377774*a + 0.2158037573*b
	m := p.L - 0.1055613458*a - 0.0638541728*b
	s := p.L - 0.0894841775*a - 1.2914855480*b
	l, m, s = l*l*l, m*m*m, s*s*s
	return [3]float64{
		4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
		-1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
		-0.0041960863*l - 0.7034186147*m + 1.7076147010*s,
	}
}

func fits(v [3]float64) bool {
	for _, x := range v {
		if x < -1e-4 || x > 1+1e-4 {
			return false
		}
	}
	return true
}

// rgb is gamma sRGB floats, chroma lowered to fit.
func (p ok) rgb() (out rgbf) {
	v := p.linear(1)
	if !fits(v) {
		lo, hi := 0.0, 1.0
		for range 16 {
			if m := (lo + hi) / 2; fits(p.linear(m)) {
				lo = m
			} else {
				hi = m
			}
		}
		v = p.linear(lo)
	}
	for i, x := range v {
		x = math.Min(1, math.Max(0, x))
		if x <= 0.0031308 {
			x *= 12.92
		} else {
			x = 1.055*math.Pow(x, 1/2.4) - 0.055
		}
		out[i] = float32(x)
	}
	return out
}

// Hex is an OKLCH colour, its hue in degrees, as "#rrggbb".
func Hex(l, c, h float64) string {
	s, k := math.Sincos(h * math.Pi / 180)
	return hexOf(ok{l, c * k, c * s}.rgb())
}

func hexOf(v rgbf) string {
	n := 0
	for _, x := range v {
		n = n<<8 | int(x*255+0.5)
	}
	return "#" + strconv.FormatInt(int64(n)+1<<24, 16)[1:]
}

// distance is how far apart two colours look, in OKLab.
func (p ok) distance(q ok) float64 { return math.Hypot(p.L-q.L, math.Hypot(p.a-q.a, p.b-q.b)) }

// seen is a sun or moon of a colour a person picked, as it shows on the sky behind it: the
// colour at its own strength and bright, moved down in lightness only as far as it must to stand
// out. The scenes' own are some steps lighter than the sky, which in light is white whatever
// their colour.
func seen(c ok, sky rgbf) ok {
	behind := okOf(hexOf(sky))
	c.L = 0.82
	for c.L > 0.5 && okOf(hexOf(c.rgb())).distance(behind) < 0.13 {
		c.L -= 0.01
	}
	return c
}
