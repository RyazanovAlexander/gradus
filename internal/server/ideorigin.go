package server

import (
	"net"
	"strconv"
	"strings"
)

// The origin of a course's IDE (DECISIONS.md, entry 45): http://{id}.localhost, on gradus's own
// port, one for each course, apart from gradus's pages and API, which 127.0.0.1 and localhost give.
// What answers in the IDE is whatever program the kit's relay joins to, and its script acts in the
// learner's browser: of another origin it reads nothing of gradus and changes nothing, and of
// another course's IDE neither. A browser takes *.localhost for this machine by itself, asking no
// DNS, and the port is that of the request: an editor may forward gradus's port to another.

// ideDomain ends the host of a course's IDE, after the course's id.
const ideDomain = ".localhost"

// ideGuard is the policy the bridge adds to every answer of a kit's web interface beside its own: it
// loads, sends and connects within its own origin, but for vscode-cdn.net, the name code-server
// gives the files of its webviews, which its service worker answers and no network. It keeps the
// ordinary requests of an interface — a remote picture in a preview, telemetry — off the internet,
// and is no boundary: a page the interface's own service worker answers comes with no policy, and
// WebRTC is held by none (DECISIONS.md, entry 45).
const ideGuard = "default-src 'self' data: blob: 'unsafe-inline' 'unsafe-eval' https://*.vscode-resource.vscode-cdn.net; " +
	"connect-src 'self' data: blob: ws://IDE https://*.vscode-resource.vscode-cdn.net; form-action 'self'"

// ideCourse is the course whose IDE the host names, and whether the host is of an IDE at all: any
// name under localhost, in any case, with the dot of the root at its end or not, on any port. What
// stands before localhost may be no course's id, several labels among it: such a host is the IDE's
// all the same, never gradus's own, and has no course.
func ideCourse(host string) (id string, ok bool) {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	return strings.CutSuffix(strings.ToLower(strings.TrimSuffix(host, ".")), ideDomain)
}

// ideHost is the host of the IDE of the course with the id, on the port of the host a request was
// sent to.
func ideHost(id, host string) string {
	return id + ideDomain + portOf(host)
}

// portOf is the port of the host, with its colon, and empty for none or for what is no port: a
// policy and an address are written with it.
func portOf(host string) string {
	_, port, err := net.SplitHostPort(host)
	if err != nil {
		return ""
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		return ""
	}
	return ":" + strconv.FormatUint(number, 10)
}

// framesIDE says whether a page of gradus asked for at host may frame the IDE of a course: at
// 127.0.0.1 or localhost, which idePolicies names. This machine has other names — [::1], where a
// port is forwarded on IPv6, any 127.*, localhost with the root's dot —, and a policy cannot name an
// address of IPv6, so a page asked for at one of them is sent to localhost (pageOf).
func framesIDE(host string) bool {
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	return host == "127.0.0.1" || strings.EqualFold(host, "localhost")
}

// idePolicies are the policies the bridge adds to an answer of the IDE of the course, asked for at
// host: only gradus's own pages may frame it, at either of gradus's names, and its own pages in
// them, as code-server's webviews are; and ideGuard.
func idePolicies(id, host string) []string {
	port := portOf(host)
	return []string{
		"frame-ancestors 'self' http://127.0.0.1" + port + " http://localhost" + port,
		strings.Replace(ideGuard, "IDE", ideHost(id, host), 1),
	}
}

// ownPolicy is the policy of gradus's own answers, asked for at host. It lets the page load only
// from this server, so a page that asks the network for anything is refused by the browser, not only
// left unwritten; an image may also be a data: — a picture of SVG the tutor's text holds, which the
// page makes of the text itself and the browser draws loading nothing (DECISIONS.md, entry 24) —,
// and a frame the IDE of a course, which cannot leave its origin for another site's then.
func ownPolicy(host string) string {
	return "default-src 'self'; img-src 'self' data:; frame-src 'self' http://*" + ideDomain + portOf(host) + "; frame-ancestors 'none'"
}
