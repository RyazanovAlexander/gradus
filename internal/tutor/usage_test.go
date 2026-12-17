package tutor

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/provider"
	"github.com/RyazanovAlexander/gradus/internal/provider/fake"
)

func TestTheTokensOfACallAreWrittenWithItsEnd(t *testing.T) {
	// A provider reports the tokens of each request of the call, or of each turn of an engine: the
	// call's end holds them added up.
	events := append([]provider.Event{}, answer...)
	events = append(events,
		provider.Usage{Input: 100, Output: 20, CacheRead: 3000, CacheWrite: 400},
		provider.Usage{Input: 5, Output: 7, CacheRead: 3400},
	)
	tu, _, _ := newTutor(t, &fake.Provider{Events: events})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	end := waitEnded(t, tu, created.ID, 2)
	want := &provider.Usage{Input: 105, Output: 27, CacheRead: 6400, CacheWrite: 400}
	if !reflect.DeepEqual(end.Usage, want) {
		t.Errorf("the usage is %+v, want %+v", end.Usage, want)
	}
	if got := entries(t, tu, created.ID); !strings.Contains(got, `"usage":{"input":105,"output":27,"cache_read":6400,"cache_write":400}`) {
		t.Errorf("the journal is\n%s", got)
	}
}

func TestACallThatFailedKeepsTheTokensItTook(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{Events: []provider.Event{provider.Usage{Input: 9, Output: 1}}, Err: errors.New("it fell")})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	end := waitEnded(t, tu, created.ID, 2)
	if end.Outcome != OutcomeFailed || !reflect.DeepEqual(end.Usage, &provider.Usage{Input: 9, Output: 1}) {
		t.Errorf("the call ended %+v", end)
	}
}

func TestACallWhoseProviderReportsNoTokensHasNone(t *testing.T) {
	tu, _, _ := newTutor(t, &fake.Provider{Events: answer})
	created, err := tu.Create("Go")
	if err != nil {
		t.Fatal(err)
	}
	if end := waitEnded(t, tu, created.ID, 2); end.Usage != nil {
		t.Errorf("the usage is %+v", end.Usage)
	}
}
