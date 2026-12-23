package server

import (
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/language"
	"github.com/RyazanovAlexander/gradus/internal/theme"
	"github.com/RyazanovAlexander/gradus/internal/token"
)

// gate lets to gradus's pages and API only who brings its token (DECISIONS.md, entry 46): any user of
// this machine reaches 127.0.0.1, and its Host and its Origin are what a program says they are. The
// browser brings the token in a cookie, which it is given by the address gradus prints; gradus mcp and
// a script in the header Authorization. Anything else is 401: of the API and of the files of the build
// an error in JSON, of a page the page that says what to open, in the language and the theme of the
// interface.
//
// A page asked for at a name of this machine that may not frame the IDE of a course is sent to
// localhost first, on the same port, with its address whole (framesIDE): the cookie is the host's.
func gate(key token.Token, set Settings, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := asksPage(r)
		switch {
		case page && !framesIDE(r.Host):
			// Of the request the address takes the port, as a number, and what follows the host.
			http.Redirect(w, r, "http://localhost"+portOf(r.Host)+pathOf(r.URL), http.StatusTemporaryRedirect)
		case page && key.InAddress(r):
			http.SetCookie(w, key.Cookie())
			again(w, http.StatusOK, withoutToken(r.URL))
		case key.Allows(r), page && opensLessonPage(key, r):
			next.ServeHTTP(w, r)
		case !page:
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "gradus answers whoever has its token: open the address it printed when it started")
		case fromAnotherSite(r):
			again(w, http.StatusUnauthorized, pathOf(r.URL))
		default:
			writeGate(w, http.StatusUnauthorized, gateFramers, "", said(set.Language(), set.Theme(), strangerTitle, strangerWhat, strangerHosts))
		}
	})
}

// asksPage says whether the request asks for a page, which a browser may show: any but one of the API
// or of a file of the build.
func asksPage(r *http.Request) bool {
	return (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
		!strings.HasPrefix(r.URL.Path, "/api/") && !strings.HasPrefix(r.URL.Path, "/assets/")
}

// pathOf is the path of the address and its query, begun by one slash: two begin a host.
func pathOf(u *url.URL) string {
	return "/" + strings.TrimLeft(u.RequestURI(), "/")
}

// withoutToken is the path of the address and its query with the token taken out.
func withoutToken(u *url.URL) string {
	left := *u
	query := left.Query()
	query.Del(token.Param)
	left.RawQuery = query.Encode()
	return pathOf(&left)
}

// fromAnotherSite says whether a link of another site leads a tab to the page, or an address that a
// site sent on. The browser holds the cookie back then, though it may have it. A frame does not count:
// one of gradus's sandbox is another site to the browser however often it asks, so again would never end.
func fromAnotherSite(r *http.Request) bool {
	return r.Header.Get("Sec-Fetch-Site") == "cross-site" && r.Header.Get("Sec-Fetch-Dest") == "document"
}

// again answers with an empty page that opens the address at once, in its own place: a request of
// gradus's own page, with which the browser sends the cookie. A redirect would not do: the browser
// counts it as the request of the page that led here, and after a link of another site — a chat, the
// terminal of an editor in the browser — it holds the cookie back.
func again(w http.ResponseWriter, status int, address string) {
	writeGate(w, status, gateFramers, `<meta http-equiv="refresh" content="0;url=`+html.EscapeString(address)+`">`, "")
}

// gatePolicy is the policy of the pages of the gate, which load nothing; who may frame one is added to it.
const gatePolicy = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; "

// gateFramers lets gradus's pages alone frame a page of the gate.
const gateFramers = "frame-ancestors 'self'"

// writeGate writes a page of the gate's own, which those framers names may frame. It is kept nowhere, and its address, which may hold the
// token, is told to no page after it.
func writeGate(w http.ResponseWriter, status int, framers, head, body string) {
	header := w.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Content-Security-Policy", gatePolicy+framers)
	header.Set("Cache-Control", "no-store")
	header.Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(status)
	_, _ = w.Write([]byte("<!doctype html>\n<meta charset=\"utf-8\">\n<title>gradus</title>\n" + head + body + "\n"))
}

// The words of the page a browser with no token gets.
var (
	strangerTitle = language.Words{
		En: "Open the address from the terminal",
		Ru: "Откройте адрес из терминала",
	}
	strangerWhat = language.Words{
		En: "gradus prints it when it starts, with a token at its end. Open it in this browser once, and this page opens without it from then on.",
		Ru: "gradus печатает его при запуске, в конце адреса — токен. Откройте его в этом браузере один раз, и дальше эта страница будет открываться без него.",
	}
	strangerHosts = language.Words{
		En: "A browser remembers 127.0.0.1 and localhost apart.",
		Ru: "127.0.0.1 и localhost браузер запоминает по отдельности.",
	}
)

// gateColours are the page's ground, its text and its quieter text in a theme, those of
// web/src/theme.css, which the page may not load.
func gateColours(chosen string) (ground, text, quiet string) {
	if chosen == theme.Light {
		return "#f7f8fa", "#1c2024", "#5c6570"
	}
	return "#0f1114", "#eceef1", "#a3abb6"
}

// said is the body of a page of the gate, in the language and the theme: its title and its paragraphs.
func said(lang, chosen string, title language.Words, paragraphs ...language.Words) string {
	ground, text, quiet := gateColours(chosen)
	body := `<style>
html { background: ` + ground + `; color: ` + text + `; font: 16px/1.5 Inter, system-ui, sans-serif; }
main { max-width: 34rem; margin: 20vh auto 0; padding: 0 1.5rem; }
h1 { font-size: 1.5rem; font-weight: 600; }
p + p { color: ` + quiet + `; }
</style>
<main lang="` + lang + `">
<h1>` + title.In(lang) + `</h1>
`
	for _, paragraph := range paragraphs {
		body += "<p>" + paragraph.In(lang) + "</p>\n"
	}
	return body + "</main>"
}
