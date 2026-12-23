// Command describe writes a scene's Drawing as JSON.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"time"

	"github.com/debkosh/sature"
)

func main() {
	id := flag.String("scene", "ranges", "the scene")
	w, h := flag.Int("w", 1280, "wide"), flag.Int("h", 800, "high")
	dark := flag.Bool("dark", false, "the dark one")
	at := flag.String("at", "2026-12-24T09:00", "when")
	flag.Parse()
	t, err := time.ParseInLocation("2006-01-02T15:04", *at, time.Local)
	if err != nil {
		log.Fatal(err)
	}
	s := sature.Named(*id)
	if s == nil {
		log.Fatal("no scene ", *id)
	}
	d, err := s.Describe(sature.Look{}, sature.Page(*w, *h), *dark, sature.SkyAt(t))
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(d)
	}
	if err != nil {
		log.Fatal(err)
	}
}
