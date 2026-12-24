// sature draws a scene as a PNG: sature -scene dunes -dark -at 2026-12-24T21:00 -o dunes.png
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"time"

	"github.com/debkosh/sature"
)

func main() {
	id := flag.String("scene", "ranges", "the scene's id, its file's name")
	w, h := flag.Int("w", 1440, "width in pixels"), flag.Int("h", 900, "height in pixels")
	dark := flag.Bool("dark", false, "the dark scheme")
	at := flag.String("at", "", "the local time, as 2026-12-24T21:00; now without it")
	colours := flag.String("colours", "", "a colour for each part, as #7fa8c9,#7a9a5a")
	pages := flag.Bool("pages", false, "a phone's three pages, each this wide")
	out := flag.String("o", "scene.png", "the file to write")
	flag.Parse()
	if err := run(*id, *w, *h, *pages, *dark, *at, *colours, *out); err != nil {
		fmt.Fprintln(os.Stderr, "sature:", err)
		os.Exit(1)
	}
}

func run(id string, w, h int, pages, dark bool, at, colours, out string) error {
	s := sature.Named(id)
	if s == nil {
		return fmt.Errorf("no scene %q", id)
	}
	if w < 1 || h < 1 {
		return fmt.Errorf("no picture is %d × %d", w, h)
	}
	t := time.Now()
	if at != "" {
		var err error
		if t, err = time.ParseInLocation("2006-01-02T15:04", at, time.Local); err != nil {
			return err
		}
	}
	view := sature.Page(w, h)
	if pages {
		view, w = sature.Pages3(w, h), 3*w
	}
	px, err := s.Draw(sature.Look{Colours: strings.Split(colours, ",")}, view, dark, sature.SkyAt(t))
	if err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := png.Encode(f, &image.NRGBA{Pix: px, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
