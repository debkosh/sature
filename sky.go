package sature

import (
	"math"
	"time"
)

// Sky is where the sun and moon are, from the time alone (no location): sunrise and sunset
// from the date at a latitude of 25°, the moon crossing the sky by night as the sun does by
// day, in its real phase. Sun and Moon are the fraction of the way across, 0 rising at the
// left to 1 setting at the right, or negative while below the horizon.
type Sky struct {
	Hour, Sunrise, Sunset float64
	Phase                 float64 // 0 new, 0.25 first quarter, 0.5 full, 0.75 last quarter
	Sun, Moon             float64
}

// Day is while the sun is up.
func (s Sky) Day() bool { return s.Sun >= 0 }

// SkyAt is the sky at a time, by its zone's clock.
func SkyAt(t time.Time) Sky {
	const lat = 25.0
	rad := math.Pi / 180
	var s Sky
	s.Hour = float64(t.Hour()) + float64(t.Minute())/60 + float64(t.Second())/3600
	decl := -23.44 * math.Cos(2*math.Pi/365.24*float64(t.YearDay()-1+10))
	cosH := math.Max(-1, math.Min(1, -math.Tan(lat*rad)*math.Tan(decl*rad)))
	half := math.Acos(cosH) / rad / 15
	noon := 12.0
	if t.IsDST() { // summer time moves it an hour
		noon++
	}
	s.Sunrise, s.Sunset = noon-half, noon+half
	s.Sun, s.Moon = (s.Hour-s.Sunrise)/(s.Sunset-s.Sunrise), -1
	if s.Sun < 0 || s.Sun > 1 {
		h := s.Hour - s.Sunset
		if h < 0 {
			h += 24
		}
		s.Sun, s.Moon = -1, math.Min(1, h/(24-(s.Sunset-s.Sunrise)))
	}
	// synodic months from the new moon of 2000-01-06 18:14 UTC
	m := float64(t.UnixMilli()-947_182_440_000) / (86_400_000 * 29.530588853)
	s.Phase = m - math.Floor(m)
	return s
}
