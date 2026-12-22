package server

import (
	"errors"
	"net/http"

	"github.com/RyazanovAlexander/gradus/internal/container"
	"github.com/RyazanovAlexander/gradus/internal/image"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/kits"
)

// kitDeletion is what the learner is told before they delete a kit of their own, as GET
// /api/kits/{id}/deletion gives it (DECISIONS.md, entry 45): the courses whose goal confirmed last names
// the kit, those changed last first, which stay and lose its container; whether Docker may hold something
// of it, as it does once the learner has confirmed it, or where nobody knows whether they have, or an
// earlier deletion of a kit of the id is not over; whether its image is being built now; and whether
// gradus keeps files of it the learner had never confirmed, which go with it:
//
//	{"courses": [{"id": "2026-12-22-100000-abcd", "name": "Haskell"}], "docker": true, "building": false,
//	 "kept": false}
type kitDeletion struct {
	Courses  []kitCourse `json:"courses"`
	Docker   bool        `json:"docker"`
	Building bool        `json:"building"`
	Kept     bool        `json:"kept"`
}

// kitCourse is a course by its id and its name.
type kitCourse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// routeKitDeletion adds the deletion of a kit of the learner's own: what goes with it, and the deletion.
func routeKitDeletion(mux *http.ServeMux, tu *tutor.Tutor, env Environment) {
	mux.HandleFunc("GET /api/kits/{id}/deletion", func(w http.ResponseWriter, r *http.Request) {
		showKitDeletion(w, r, tu, env)
	})
	mux.HandleFunc("DELETE /api/kits/{id}", func(w http.ResponseWriter, r *http.Request) {
		deleteKit(w, r, env)
	})
}

// showKitDeletion answers with the kitDeletion of a kit of the learner's folder, whatever its state; any
// other, one of the binary among them, is 404; and while the folder cannot be read, when no kit of it is
// known to be there or not, 500. It changes nothing.
func showKitDeletion(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor, env Environment) {
	id := r.PathValue("id")
	now := tu.Registry().Now()
	own, found := now.OwnKit(id)
	switch {
	case found:
	case now.Fault != nil && now.Named(id).Standing == kits.Unreadable:
		fail(w, unreadFolder(now.Fault))
		return
	default:
		writeError(w, http.StatusNotFound, kits.ErrNoOwn.Error())
		return
	}
	all, err := tu.Store().List()
	if err != nil {
		fail(w, err)
		return
	}
	shown := kitDeletion{Courses: []kitCourse{}, Building: env.Building(id), Kept: tu.Registry().Kept(own)}
	shown.Docker = own.EverConfirmed() || shown.Building || now.MarksFault != nil || tu.Registry().Removing(id)
	for _, each := range all {
		// One whose journal cannot be read, or deleted meanwhile, has no goal anybody knows.
		if kit, err := tu.KitID(each.ID); err == nil && kit == id {
			shown.Courses = append(shown.Courses, kitCourse{ID: each.ID, Name: each.Name})
		}
	}
	writeJSON(w, http.StatusOK, shown)
}

// deleteKit deletes the kit of the learner's own, whatever its state, on their action in the dialog that
// asks for it (DECISIONS.md, entry 45), and answers once it is over: 204, or, where Docker did not answer
// or refused, 200 with what may be in Docker still, the kit deleted all the same:
//
//	{"left": {"images": ["gradus-course:1000-1000-own-haskell-0a1b2c3d-*"],
//	          "volume": "gradus-cache-1000-own-haskell-0a1b2c3d", "error": "…", "silent": true}}
//
// Asked for again, it goes on with what is left. A kit that is not there, with nothing of it left, one of
// the binary among them, is 404; 500 is a deletion that did not begin, or files that stay, and it may be
// asked for again; and once gradus stops, 503. The deletion goes on whatever happens to the page. The
// request has no body, as that of a course's deletion, and is refused to another site as it is.
func deleteKit(w http.ResponseWriter, r *http.Request, env Environment) {
	waitForDocker(w)
	left, err := env.Delete(r.PathValue("id"))
	switch {
	case errors.Is(err, container.ErrStopping):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case err != nil:
		refuseKit(w, err)
	case left != nil:
		writeJSON(w, http.StatusOK, map[string]*image.Left{"left": left})
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
