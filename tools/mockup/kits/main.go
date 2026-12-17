// Command kits prints the kits built into gradus as the board of the kits of the interface mockup
// draws their tiles (DECISIONS.md, entries 23 and 41): the server of the mockup, tools/mockup/serve.mjs,
// runs it for each request of /kits.js, so that the board's tiles are those of kits/ as gradus reads
// them — by package kits, strictly, in the order of their ids — and the board names no kit. Each
// kit is its id, its name, what it is for in each language of the interface, its categories, each
// its key and its name in each language, in the order the kit names them, by which the board
// filters its tiles, and the picture of its tile as an address of data:
//
//	[{"id": "go", "name": "Go", "purpose": {"en": "…", "ru": "…"},
//	  "categories": [{"id": "languages", "name": {"en": "…", "ru": "…"}}],
//	  "picture": "data:image/svg+xml;base64,…"}]
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/RyazanovAlexander/gradus/kits"
)

// tile is a kit as the board of the kits draws its tile.
type tile struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Purpose    words      `json:"purpose"`
	Categories []category `json:"categories"`
	Picture    string     `json:"picture"`
}

// words are a text in each language of the interface.
type words struct {
	En string `json:"en"`
	Ru string `json:"ru"`
}

// category is a category of a kit: its key and its name.
type category struct {
	ID   string `json:"id"`
	Name words  `json:"name"`
}

// write prints the tiles of the kits ks to w, as JSON.
func write(w io.Writer, ks []kits.Kit) error {
	tiles := make([]tile, 0, len(ks))
	for _, kit := range ks {
		categories := make([]category, 0, len(kit.Categories))
		for _, c := range kit.Categories {
			categories = append(categories, category{ID: c.ID, Name: words{En: c.Name.En, Ru: c.Name.Ru}})
		}
		tiles = append(tiles, tile{
			ID:         kit.ID,
			Name:       kit.Name,
			Purpose:    words{En: kit.Purpose.En, Ru: kit.Purpose.Ru},
			Categories: categories,
			Picture:    "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(kit.Picture),
		})
	}
	return json.NewEncoder(w).Encode(tiles)
}

func main() {
	if err := write(os.Stdout, kits.Builtin); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
