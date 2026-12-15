package server

import (
	"errors"
	"html"
	"net/http"
	"net/url"
	"strconv"

	"github.com/RyazanovAlexander/gradus/internal/course"
	"github.com/RyazanovAlexander/gradus/internal/pages"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
)

// The page of a lesson (DECISIONS.md, entry 24, "the page of a lesson"): the tutor's own HTML, with
// its script, served at an address of gradus's own with a policy that sandboxes it. Its sandbox
// gives it an opaque origin, never gradus's, and its default-src 'none' loads nothing and connects
// nowhere — neither the network nor gradus's API —, and lets it no frame of an address and no
// worker; its script and its style are its own, inline. webrtc 'block' closes WebRTC where the
// browser knows the directive — Chromium 159 does not, and says so in the page's console —, in the
// frames the page makes too, which take its policy. Only gradus's own pages may frame it.
const pagePolicy = "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; " +
	"style-src 'unsafe-inline'; img-src data:; font-src data:; webrtc 'block'; frame-ancestors 'self'"

// framePolicy is that of gradus's frame of a page opened in a tab of its own: it loads nothing but
// the page, in a frame of gradus's address, which the page's own navigation cannot leave.
const framePolicy = "default-src 'none'; frame-src 'self'; style-src 'unsafe-inline'; base-uri 'none'; " +
	"form-action 'none'; frame-ancestors 'none'"

// routePages adds the pages of the lessons of a course, each at /pages/{id}/{seq}, by the seq of
// the call of show_page that made it: 404 for a course or a page that is not there — a call of
// another tool, one refused, or one whose result is not written yet. The page itself is given only
// to a frame, as the browser's Sec-Fetch-Dest says the request is: a page at the top of a tab of
// its own could navigate itself to any address, which no policy of its own forbids, while a frame's
// navigation is held by the policy of the page around it. Anything else — the tab the card of a
// closed lesson opens — is given gradus's own frame of it, framed, whose frame-src holds it to
// gradus's address. A browser that sends no Sec-Fetch-Dest gets the frame, and its frame, which
// asks with ?framed, the page, so that it does not frame itself again.
func routePages(mux *http.ServeMux, tu *tutor.Tutor) {
	mux.HandleFunc("GET /pages/{id}/{seq}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		seq, err := strconv.ParseInt(r.PathValue("seq"), 10, 64)
		if err != nil || seq < 1 || !tu.Store().Has(id) {
			http.NotFound(w, r)
			return
		}
		entries, err := tu.Store().Entries(id)
		if err != nil {
			fail(w, err)
			return
		}
		title, page, err := pages.HTML(entries, seq)
		switch {
		case errors.Is(err, pages.ErrNoPage), errors.Is(err, course.ErrNotFound):
			http.NotFound(w, r)
			return
		case err != nil:
			fail(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Referrer-Policy", "no-referrer")
		dest := r.Header.Get("Sec-Fetch-Dest")
		if dest != "iframe" && (dest != "" || !r.URL.Query().Has("framed")) {
			w.Header().Set("Content-Security-Policy", framePolicy)
			w.Header().Set("X-Frame-Options", "DENY")
			_, _ = w.Write([]byte(framed(id, seq, title)))
			return
		}
		w.Header().Set("Content-Security-Policy", pagePolicy)
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		_, _ = w.Write([]byte(pages.Document(page)))
	})
}

// framed is gradus's frame of the page the call numbered seq made, for a tab of its own: the page
// in a frame as wide and tall as the tab, sandboxed as the lesson's frame is, under its title.
func framed(id string, seq int64, title string) string {
	src := "/pages/" + url.PathEscape(id) + "/" + strconv.FormatInt(seq, 10) + "?framed"
	return `<!doctype html>
<html>
<head>
<meta charset="utf-8">
<title>` + html.EscapeString(title) + `</title>
<style>html, body { height: 100%; margin: 0; } iframe { display: block; width: 100%; height: 100%; border: 0; }</style>
</head>
<body><iframe src="` + html.EscapeString(src) + `" title="` + html.EscapeString(title) + `" sandbox="allow-scripts" referrerpolicy="no-referrer"></iframe></body>
</html>
`
}
