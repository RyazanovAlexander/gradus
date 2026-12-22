package server

import (
	"cmp"
	"net/http"
	"slices"

	"github.com/RyazanovAlexander/gradus/kits"
)

// kitList is what the page of kits shows, as GET /api/kits gives it (DECISIONS.md, entries 36, 41 and
// 45): the tiles of the kits of the binary and of the learner's own, whatever the state of these; why
// the folder of the learner's own could not be read, if it could not, and none of them is among the
// tiles then; and why their confirmations could not be, if they could not, and none is confirmed then.
// Both are in English, as the errors of a build are:
//
//	{"kits": [{"id": "go", "name": "Go", "purpose": "…",
//	           "categories": [{"id": "languages", "name": "Programming languages"}]},
//	          {"id": "own-haskell", "name": "Haskell", …, "standing": "unconfirmed", "hash": "9f86…"}],
//	 "fault": "…", "marksFault": "…"}
type kitList struct {
	Kits       []listedKit `json:"kits"`
	Fault      string      `json:"fault,omitempty"`
	MarksFault string      `json:"marksFault,omitempty"`
}

// listedKit is a tile of kitList. That of a kit of the learner's own alone says what the kit is now —
// kits.Ready, kits.Unconfirmed or kits.Unreadable —, and the hash of its files, by which the page asks
// for its picture anew once they change; and, of one that is ready, how its example ended. Of one gradus cannot read there is the name of its folder,
// with no purpose and no category: the page of the kit says why.
type listedKit struct {
	kitTile
	Standing kits.Standing `json:"standing,omitempty"`
	Hash     string        `json:"hash,omitempty"`
	// Example is how the example of a kit that is ready ended, when gradus ran it last.
	Example kits.CheckOutcome `json:"example,omitempty"`
}

// kitTile is a kit in a few words, with its categories, in the order the kit names them, by which the
// page of kits filters its tiles.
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
	Commands     []kits.Command  `json:"commands"`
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

// picturePolicy is that of the picture of a kit opened as a page of its own, which a kit of the
// learner's own not confirmed has too (DECISIONS.md, entry 45): no script runs in it, nothing loads,
// and no page frames it.
const picturePolicy = "sandbox; default-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// routeKits adds the kits, as they are at each request, now, which the page of kits shows and launches
// nothing of: their tiles, with those of the learner's own whatever their state, and the picture of a
// tile, an SVG file of the kit's own, 404 for a kit that is not there or cannot be read; a kit by its
// id, and the description of its environment in HTML, at /kits/{id}/environment, 404 for a kit that is
// not there or has none — the words of all in the language of the interface, lang —; and the pages of
// the interface that show them, the page of the kits at /kits and the page of a kit at /kits/{id}, 404
// for a kit that is not there, as for a course. A kit by its id is one a course may take (DECISIONS.md,
// entries 41 and 45): one of the learner's own is not until they confirm it, on its page, which is
// there for a kit that waits for it or cannot be read too (routeConfirmation).
func routeKits(mux *http.ServeMux, page page, now func() kits.Snapshot, lang func() string) {
	all := func() []kits.Kit { return now().Kits }
	mux.HandleFunc("GET /kits", func(w http.ResponseWriter, r *http.Request) {
		page(w, r)
	})
	mux.HandleFunc("GET /kits/{id}", func(w http.ResponseWriter, r *http.Request) {
		if now().Named(r.PathValue("id")).Standing == kits.Gone {
			http.NotFound(w, r)
			return
		}
		page(w, r)
	})
	mux.HandleFunc("GET /api/kits", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, listOf(now(), lang()))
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
		shown := now()
		kit, found := kits.Find(shown.Kits, id)
		if own, is := shown.OwnKit(id); is {
			kit, found = own.Kit, own.Err == nil
		}
		if !found {
			writeError(w, http.StatusNotFound, "there is no picture of a kit "+id)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Content-Security-Policy", picturePolicy)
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

// listOf is what the page of kits shows of the snapshot, in the language of the interface. The kits are
// in the order of their ids, a kit of the learner's own by the name of its folder, among those of the
// binary and after one of the same name.
func listOf(now kits.Snapshot, lang string) kitList {
	list := kitList{Kits: make([]listedKit, 0, len(now.Kits)+len(now.Own))}
	for _, kit := range now.Kits {
		if !kit.Own() {
			list.Kits = append(list.Kits, listedKit{kitTile: tileOf(kit, lang)})
		}
	}
	for _, own := range now.Own {
		tile := tileOf(own.Kit, lang)
		if own.Err != nil {
			tile.ID, tile.Name = own.ID, kits.FolderOf(own.ID)
		}
		named := now.Named(own.ID)
		listed := listedKit{kitTile: tile, Standing: named.Standing, Hash: own.Hash}
		if named.Standing == kits.Ready && named.Kit.Checked != nil {
			listed.Example = named.Kit.Checked.Outcome
		}
		list.Kits = append(list.Kits, listed)
	}
	slices.SortStableFunc(list.Kits, func(a, b listedKit) int {
		return cmp.Compare(kits.FolderOf(a.ID), kits.FolderOf(b.ID))
	})
	if now.Fault != nil {
		list.Fault = unreadFolder(now.Fault).Error()
	}
	if now.MarksFault != nil {
		list.MarksFault = now.MarksFault.Error()
	}
	return list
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
		Commands:     kit.Commands.Said(),
		LimitSeconds: kit.Commands.LimitSeconds(),
		Widen:        kit.Container.Widened(),
	})
}

// tileOf is the tile of the kit in the language of the interface.
func tileOf(kit kits.Kit, lang string) kitTile {
	categories := make([]kitCategory, 0, len(kit.Categories))
	for _, category := range kit.Categories {
		categories = append(categories, kitCategory{ID: category.ID, Name: category.Name.In(lang)})
	}
	return kitTile{ID: kit.ID, Name: kit.Name, Purpose: kit.Purpose.In(lang), Categories: categories}
}
