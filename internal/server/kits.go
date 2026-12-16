package server

import (
	"log"
	"math"
	"net/http"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/kits"
)

// kitTile is a tile of the page of kits (DECISIONS.md, entry 36); GET /api/kits gives them all:
//
//	[{"id": "go", "name": "Go", "purpose": "…"}]
type kitTile struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Purpose string `json:"purpose"`
}

// kitPage is a kit as GET /api/kits/{id} gives it, its page: its description, from the kit's file;
// the steps of its image, in order, each its name, the versions among them, and the layer of the
// diagram it lies on, from the Dockerfile in the binary; and what the tutor may run, from the
// kit's teacher.yaml — each command with the flags that may follow it, [] for none, and whether paths
// may follow them — and for how long at most, in whole seconds, a fraction of one rounded up:
//
//	{"id": "go", "name": "Go", "purpose": "…", "description": "…",
//	 "steps": [{"name": "code-server 4.149.1", "layer": "ide"}, …],
//	 "commands": [{"run": ["go", "test"], "flags": ["-race", …], "paths": true}, …],
//	 "limitSeconds": 120}
//
// It holds no state of the image: the page asks GET /api/environment for it.
type kitPage struct {
	kitTile
	Description  string       `json:"description"`
	Steps        []kitStep    `json:"steps"`
	Commands     []kitCommand `json:"commands"`
	LimitSeconds int          `json:"limitSeconds"`
}

// kitStep is a step of the image's Dockerfile as a kit's page gives it: its name and its layer.
type kitStep struct {
	Name  string `json:"name"`
	Layer string `json:"layer"`
}

// kitCommand is a command of a kit's teacher.yaml as the kit's page gives it.
type kitCommand struct {
	Run   []string `json:"run"`
	Flags []string `json:"flags"`
	Paths bool     `json:"paths"`
}

// layeredSteps are the steps of the image's Dockerfile, with their layers; a variable, so that a
// test can give a Dockerfile that has none.
var layeredSteps = image.LayeredSteps

// registry are the kits the server gives, those of the binary (DECISIONS.md, entry 41); a
// variable, so that a test can give the kit of its own beside them.
var registry = kits.Builtin

// routeKits adds the kits built into the binary, which the page of kits shows and launches nothing
// of: their tiles, a kit by its id — their words in the language of the interface, lang — and the
// picture of its tile, an SVG file of the kit's own, 404 for a kit that is not there; and the
// pages of the interface that show them, the page of the kits at /kits and the page of a kit at
// /kits/{id}, 404 for a kit that is not there, as for a course.
func routeKits(mux *http.ServeMux, page page, lang func() string) {
	mux.HandleFunc("GET /kits", func(w http.ResponseWriter, r *http.Request) {
		page(w, r)
	})
	mux.HandleFunc("GET /kits/{id}", func(w http.ResponseWriter, r *http.Request) {
		if _, found := kitOf(r.PathValue("id")); !found {
			http.NotFound(w, r)
			return
		}
		page(w, r)
	})
	mux.HandleFunc("GET /api/kits", func(w http.ResponseWriter, _ *http.Request) {
		tiles := make([]kitTile, 0, len(registry))
		for _, kit := range registry {
			tiles = append(tiles, tileOf(kit, lang()))
		}
		writeJSON(w, http.StatusOK, tiles)
	})
	mux.HandleFunc("GET /api/kits/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		kit, found := kitOf(id)
		if !found {
			writeError(w, http.StatusNotFound, "there is no kit "+id)
			return
		}
		serveKit(w, kit, lang())
	})
	mux.HandleFunc("GET /api/kits/{id}/picture", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		kit, found := kitOf(id)
		if !found {
			writeError(w, http.StatusNotFound, "there is no kit "+id)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write(kit.Picture)
	})
}

// kitOf is the kit built into the binary with the id, if there is one.
func kitOf(id string) (kits.Kit, bool) {
	for _, kit := range registry {
		if kit.ID == id {
			return kit, true
		}
	}
	return kits.Kit{}, false
}

// serveKit writes the page of the kit in the language of the interface, or 500 if the Dockerfile in
// the binary names no steps.
func serveKit(w http.ResponseWriter, kit kits.Kit, lang string) {
	layered, err := layeredSteps()
	if err != nil {
		log.Printf("gradus: the steps of the image: %v", err)
		writeError(w, http.StatusInternalServerError, "the steps of the image: "+err.Error())
		return
	}
	steps := make([]kitStep, len(layered))
	for i, step := range layered {
		steps[i] = kitStep{Name: image.StepIn(step.Name, lang), Layer: step.Layer}
	}
	commands := make([]kitCommand, 0, len(kit.Commands.Commands))
	for _, command := range kit.Commands.Commands {
		flags := command.Flags
		if flags == nil {
			flags = []string{}
		}
		commands = append(commands, kitCommand{Run: command.Run, Flags: flags, Paths: command.Paths})
	}
	writeJSON(w, http.StatusOK, kitPage{
		kitTile:      tileOf(kit, lang),
		Description:  kit.Description.In(lang),
		Steps:        steps,
		Commands:     commands,
		LimitSeconds: wholeSeconds(kit.Commands.Limit),
	})
}

// wholeSeconds is the duration in whole seconds, a fraction of one rounded up: a limit of half a
// second is not said to be none.
func wholeSeconds(d time.Duration) int {
	return int(math.Ceil(d.Seconds()))
}

// tileOf is the tile of the kit in the language of the interface.
func tileOf(kit kits.Kit, lang string) kitTile {
	return kitTile{ID: kit.ID, Name: kit.Name, Purpose: kit.Purpose.In(lang)}
}
