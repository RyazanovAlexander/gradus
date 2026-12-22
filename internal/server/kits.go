package server

import (
	"math"
	"net/http"
	"time"

	"github.com/RyazanovAlexander/gradus/kits"
)

// kitTile is a tile of the page of kits (DECISIONS.md, entries 36 and 41), with the kit's
// categories, in the order the kit names them, by which the page filters its tiles; GET /api/kits
// gives them all:
//
//	[{"id": "go", "name": "Go", "purpose": "…",
//	  "categories": [{"id": "languages", "name": "Programming languages"}]}]
type kitTile struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	Purpose    string        `json:"purpose"`
	Categories []kitCategory `json:"categories"`
}

// kitCategory is a category of a kit in the language of the interface: its key and its name.
type kitCategory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// kitPage is a kit as GET /api/kits/{id} gives it, its page: its description, from the kit's file;
// the description of its environment, the kit's own (DECISIONS.md, entry 41) — null for a kit
// with none, its text for Markdown, and for HTML its form alone, the page framing
// /kits/{id}/environment —; its examples of courses, each its title, its level, its request and its
// topics; what the tutor may run, from the kit's teacher.yaml — each command
// with the flags that may follow it, [] for none, and whether paths may follow them — and for how
// long at most, in whole seconds, a fraction of one rounded up; and the names of gradus's short list
// that widen the boundary of the kit's container (DECISIONS.md, entry 44), in gradus's order, [] for
// none, which the page says in gradus's own words:
//
//	{"id": "go", "name": "Go", "purpose": "…", "categories": […], "description": "…",
//	 "environment": {"form": "html"},
//	 "examples": [{"title": "…", "level": "…", "request": "…", "topics": ["…", …]}, …],
//	 "commands": [{"run": ["go", "test"], "flags": ["-race", …], "paths": true}, …],
//	 "limitSeconds": 120, "widen": []}
//
// It holds no state of the image: the page asks GET /api/environment for it.
type kitPage struct {
	kitTile
	Description  string          `json:"description"`
	Environment  *kitEnvironment `json:"environment"`
	Examples     []kitExample    `json:"examples"`
	Commands     []kitCommand    `json:"commands"`
	LimitSeconds int             `json:"limitSeconds"`
	Widen        []kits.Widening `json:"widen"`
}

// kitExample is an example of a course on a kit (DECISIONS.md, entry 41) in the language of the
// interface: its title, its level, the request the start screen takes, and its topics.
type kitExample struct {
	Title   string   `json:"title"`
	Level   string   `json:"level"`
	Request string   `json:"request"`
	Topics  []string `json:"topics"`
}

// kitEnvironment is the description of a kit's environment as its page gives it: its form, and its
// text in the language of the interface when it is Markdown, which the page draws itself.
type kitEnvironment struct {
	Form kits.Form `json:"form"`
	Text string    `json:"text,omitempty"`
}

// environmentPolicy is that of the description of a kit's environment in HTML (DECISIONS.md, entry
// 41): a document of the kit's own, its style and pictures inline, in which no script runs — the
// sandbox allows none, and nothing allows a script —, nothing outside it loads, and no form is sent.
// The sandbox keeps gradus's origin, so that the page of the kit, which frames it, measures it and
// gives it the theme and the colours of the interface; only gradus's own pages may frame it.
const environmentPolicy = "sandbox allow-same-origin; default-src 'none'; style-src 'unsafe-inline'; " +
	"img-src data:; font-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"

// kitCommand is a command of a kit's teacher.yaml as the kit's page gives it.
type kitCommand struct {
	Run   []string `json:"run"`
	Flags []string `json:"flags"`
	Paths bool     `json:"paths"`
}

// routeKits adds the kits built into the binary, which the page of kits shows and launches nothing
// of: their tiles, a kit by its id — their words in the language of the interface, lang — and the
// picture of its tile, an SVG file of the kit's own, 404 for a kit that is not there; the
// description of a kit's environment in HTML, at /kits/{id}/environment, 404 for a kit that is not
// there or has none; and the pages of the interface that show them, the page of the kits at /kits
// and the page of a kit at /kits/{id}, 404 for a kit that is not there, as for a course. The kits
// are the tutor's, those a course may take (DECISIONS.md, entry 41), all, as they are at each request.
func routeKits(mux *http.ServeMux, page page, all func() []kits.Kit, lang func() string) {
	mux.HandleFunc("GET /kits", func(w http.ResponseWriter, r *http.Request) {
		page(w, r)
	})
	mux.HandleFunc("GET /kits/{id}", func(w http.ResponseWriter, r *http.Request) {
		if _, found := kits.Find(all(), r.PathValue("id")); !found {
			http.NotFound(w, r)
			return
		}
		page(w, r)
	})
	mux.HandleFunc("GET /api/kits", func(w http.ResponseWriter, _ *http.Request) {
		tiles := []kitTile{}
		for _, kit := range all() {
			tiles = append(tiles, tileOf(kit, lang()))
		}
		writeJSON(w, http.StatusOK, tiles)
	})
	mux.HandleFunc("GET /api/kits/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		kit, found := kits.Find(all(), id)
		if !found {
			writeError(w, http.StatusNotFound, "there is no kit "+id)
			return
		}
		serveKit(w, kit, lang())
	})
	mux.HandleFunc("GET /api/kits/{id}/picture", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		kit, found := kits.Find(all(), id)
		if !found {
			writeError(w, http.StatusNotFound, "there is no kit "+id)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write(kit.Picture)
	})
	mux.HandleFunc("GET /kits/{id}/environment", func(w http.ResponseWriter, r *http.Request) {
		kit, found := kits.Find(all(), r.PathValue("id"))
		if !found || kit.Environment.Form != kits.HTML {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", environmentPolicy)
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(kit.Environment.Text.In(lang())))
	})
}

// serveKit writes the page of the kit in the language of the interface.
func serveKit(w http.ResponseWriter, kit kits.Kit, lang string) {
	var environment *kitEnvironment
	switch kit.Environment.Form {
	case kits.Markdown:
		environment = &kitEnvironment{Form: kits.Markdown, Text: kit.Environment.Text.In(lang)}
	case kits.HTML:
		environment = &kitEnvironment{Form: kits.HTML}
	}
	commands := make([]kitCommand, 0, len(kit.Commands.Commands))
	for _, command := range kit.Commands.Commands {
		flags := command.Flags
		if flags == nil {
			flags = []string{}
		}
		commands = append(commands, kitCommand{Run: command.Run, Flags: flags, Paths: command.Paths})
	}
	examples := make([]kitExample, 0, len(kit.Examples))
	for _, example := range kit.Examples {
		topics := make([]string, 0, len(example.Topics))
		for _, topic := range example.Topics {
			topics = append(topics, topic.In(lang))
		}
		examples = append(examples, kitExample{
			Title: example.Title.In(lang), Level: example.Level.In(lang), Request: example.Request.In(lang), Topics: topics,
		})
	}
	writeJSON(w, http.StatusOK, kitPage{
		kitTile:      tileOf(kit, lang),
		Description:  kit.Description.In(lang),
		Environment:  environment,
		Examples:     examples,
		Commands:     commands,
		LimitSeconds: wholeSeconds(kit.Commands.Limit),
		Widen:        kit.Container.Widened(),
	})
}

// wholeSeconds is the duration in whole seconds, a fraction of one rounded up: a limit of half a
// second is not said to be none.
func wholeSeconds(d time.Duration) int {
	return int(math.Ceil(d.Seconds()))
}

// tileOf is the tile of the kit in the language of the interface.
func tileOf(kit kits.Kit, lang string) kitTile {
	categories := make([]kitCategory, 0, len(kit.Categories))
	for _, category := range kit.Categories {
		categories = append(categories, kitCategory{ID: category.ID, Name: category.Name.In(lang)})
	}
	return kitTile{ID: kit.ID, Name: kit.Name, Purpose: kit.Purpose.In(lang), Categories: categories}
}
