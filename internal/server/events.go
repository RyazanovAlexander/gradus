package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/token"
	"github.com/RyazanovAlexander/gradus/internal/tutor"
	"github.com/RyazanovAlexander/gradus/kits"
)

// heartbeat is how often a stream with nothing to say writes a comment, so that a connection
// between the page and gradus — a port the editor forwards — is not closed for being idle, and a
// page that is gone is found out. A variable, so that a test need not wait as long.
var heartbeat = 15 * time.Second

// The data of the events of the stream but entry, which is the journal's entry as it is.
type (
	callData struct {
		Call int64 `json:"call"`
	}
	textData struct {
		Call int64  `json:"call"`
		Text string `json:"text"`
	}
	quotaData struct {
		Status  string       `json:"status"`
		Windows []windowData `json:"windows"`
	}
	windowData struct {
		Name     string    `json:"name"`
		Used     float64   `json:"used"`
		ResetsAt time.Time `json:"resetsAt,omitzero"`
	}
)

// streamEvents is what happens in the course, as server-sent events, until the page goes or
// gradus stops:
//
//   - entry — an entry of the journal, with its seq as the event's id. First every entry after
//     the one Last-Event-ID names, all of them without it, then each as it is written. A browser
//     that comes again sends the id of the last one it was given, and is given what it missed.
//   - call — {"call"}: the seq of the call of the model under way, 0 if none is: when the page
//     came, after the entries it is given first, so that a call.started with no call.ended, which
//     a crash of gradus leaves, is known for no call under way; then 0 again where no entry says
//     that no call runs — a call that could not start, or whose end could not be written.
//   - delta — {"call", "text"}: the next piece of the message the model is writing.
//   - partial — {"call", "text"}: the whole of that message so far, given to a page that comes
//     while it is written; it replaces what the page has of it.
//   - quota — {"status", "windows": [{"name", "used", "resetsAt"}]}: the share of the learner's
//     subscription that is used, the last gradus knows, then each new one.
//   - ide — the state of the course's IDE, as GET /api/courses/{id}/ide gives it: when the page
//     comes, then each new one, at most once in minInterval (watchIDE). It is here, not in a stream
//     of its own, since a browser keeps six connections to an origin, and the IDE in its frame
//     needs its own.
//   - deleted — {}: the course is deleted (DECISIONS.md, entry 37); the stream ends after it, and the
//     page leaves the course.
//
// Each stream is a page of the course that is open, which keeps the course's container: once none
// has been for its grace, the container stops (container.Manager.Hold). The stream outlives the
// write timeout of the server: each write sets its own deadline.
func streamEvents(w http.ResponseWriter, r *http.Request, tu *tutor.Tutor, ide IDE, env Environment, key token.Token, lang func() string) {
	var after int64
	if last := r.Header.Get("Last-Event-ID"); last != "" {
		var err error
		if after, err = strconv.ParseInt(last, 10, 64); err != nil || after < 0 {
			writeError(w, http.StatusBadRequest, "Last-Event-ID is the number of an entry, not "+strconv.Quote(last))
			return
		}
	}
	watch, err := tu.Watch(r.PathValue("id"), after)
	if err != nil {
		fail(w, err)
		return
	}
	defer watch.Close()

	stream := &eventStream{w: w, rc: http.NewResponseController(w)}
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	// HEAD, which GET takes too, is answered by the headers alone: it has no body to stream.
	if r.Method == http.MethodHead {
		return
	}
	id := r.PathValue("id")
	defer ide.Hold(id)()
	ideStates, stopIDE := watchIDE(r.Context(), ideAddress(id, r.Host, key), ide, env, id, func() kits.Named {
		// A journal that cannot be read is the stream's to say: the IDE is of no kit meanwhile.
		named, _ := tu.Kit(id)
		return named
	}, lang)
	defer stopIDE()
	for _, event := range watch.Backlog {
		if stream.event(event) != nil {
			return
		}
	}
	if stream.flush() != nil {
		return
	}
	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	for {
		var err error
		select {
		case event, ok := <-watch.Events:
			if !ok {
				// The page fell behind and was let go: it comes again for what it missed.
				return
			}
			err = stream.event(event)
			if _, deleted := event.(tutor.Deleted); deleted && err == nil {
				_ = stream.flush()
				return
			}
		case state := <-ideStates:
			err = stream.send("ide", "", state)
		case <-ticker.C:
			err = stream.write(": ping\n\n")
		case <-r.Context().Done():
			return
		}
		if err == nil {
			err = stream.flush()
		}
		if err != nil {
			return
		}
	}
}

// eventStream writes server-sent events, each under a deadline of its own.
type eventStream struct {
	w  http.ResponseWriter
	rc *http.ResponseController
}

func (s *eventStream) event(event tutor.Event) error {
	switch e := event.(type) {
	case tutor.Entry:
		return s.send("entry", strconv.FormatInt(e.Seq, 10), e.Entry)
	case tutor.Call:
		return s.send("call", "", callData(e))
	case tutor.Delta:
		return s.send("delta", "", textData(e))
	case tutor.Partial:
		return s.send("partial", "", textData(e))
	case tutor.Quota:
		return s.send("quota", "", quota(e.Quota))
	case tutor.Deleted:
		return s.send("deleted", "", struct{}{})
	}
	return fmt.Errorf("an event the stream does not know: %T", event)
}

func quota(q provider.Quota) quotaData {
	data := quotaData{Status: q.Status, Windows: []windowData{}}
	for _, w := range q.Windows {
		data.Windows = append(data.Windows, windowData(w))
	}
	return data
}

// send writes one event; JSON has no line break in it, so its data is one line.
func (s *eventStream) send(name, id string, data any) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	text := "event: " + name + "\n"
	if id != "" {
		text += "id: " + id + "\n"
	}
	return s.write(text + "data: " + string(body) + "\n\n")
}

// write writes the text with the server's write timeout from now, not from when the stream began.
func (s *eventStream) write(text string) error {
	if err := s.rc.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	_, err := s.w.Write([]byte(text))
	return err
}

func (s *eventStream) flush() error {
	return s.rc.Flush()
}
