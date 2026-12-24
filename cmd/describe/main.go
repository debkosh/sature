// Command describe writes the shipped scenes as drawings (DRAWING.md): <scene>-<view>.json for
// a wide page, 1.6 times as wide as high, and for a phone's three pages, each 0.462.
//
//	describe <folder> [scene ...]
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/debkosh/sature"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("describe <folder> [scene ...]")
	}
	for _, s := range sature.All() {
		if len(os.Args) > 2 && !slices.Contains(os.Args[2:], s.ID) {
			continue
		}
		for name, v := range map[string]sature.View{"wide": sature.Page(1600, 1000), "phone": sature.Pages3(462, 1000)} {
			d, err := s.Describe(v)
			var data []byte
			if err == nil {
				data, err = json.Marshal(d)
			}
			file := filepath.Join(os.Args[1], s.ID+"-"+name+".json")
			if err == nil {
				err = os.WriteFile(file, data, 0o644)
			}
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("%-22s %3d steps %4d KB\n", filepath.Base(file), len(d.Steps), len(data)/1024)
		}
	}
}
