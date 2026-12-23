package token

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// The token is made once, in a file of its owner alone, and read again; a file that holds none, or is
// gone, gives another.
func TestTheTokenIsMadeOnceAndKept(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gradus", "courses")
	first, err := Load(dir, t.Errorf)
	if err != nil {
		t.Fatal(err)
	}
	if !written.MatchString(first.Secret()) {
		t.Fatalf("the token is %q", first.Secret())
	}
	path := filepath.Join(dir, FileName)
	if info, err := os.Stat(path); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0o600) {
		t.Errorf("the file is %v, %v", info, err)
	}
	if again, err := Load(dir, t.Errorf); err != nil || again != first {
		t.Errorf("loaded again it is another, %v", err)
	}
	if read, err := Read(dir); err != nil || read != first {
		t.Errorf("read it is another, %v", err)
	}
	for _, broken := range []string{"", "\n", "short", strings.ToUpper(first.Secret()), first.Secret() + first.Secret()} {
		if err := os.WriteFile(path, []byte(broken), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(dir); !errors.Is(err, errNoToken) {
			t.Errorf("a file of %q is read: %v", broken, err)
		}
		if made, err := Load(dir, t.Errorf); err != nil || made == first || !written.MatchString(made.Secret()) {
			t.Errorf("a file of %q leaves %v", broken, err)
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("no file is read: %v", err)
	}
	if made, err := Load(dir, t.Errorf); err != nil || made == first {
		t.Errorf("with the file deleted the token is the same, %v", err)
	}
}

// Graduses that start at once on one folder have one token.
func TestStartsAtOnceHaveOneToken(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no lock of a folder")
	}
	dir := t.TempDir()
	tokens := make([]Token, 16)
	var group sync.WaitGroup
	for i := range tokens {
		group.Go(func() {
			var err error
			if tokens[i], err = Load(dir, t.Errorf); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	for _, one := range tokens {
		if one != tokens[0] {
			t.Fatal("two starts have two tokens")
		}
	}
}

// A file others may read is closed to them, and the token they may have read is no longer gradus's.
func TestAFileOpenToOthersIsClosed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the modes of Windows do not say who may read")
	}
	dir := t.TempDir()
	first, err := Load(dir, t.Errorf)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, FileName)
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	var said string
	says := func(format string, args ...any) { said += fmt.Sprintf(format, args...) }
	second, err := Load(dir, says)
	if err != nil || second == first || !strings.Contains(said, path) || strings.Contains(said, second.Secret()) {
		t.Errorf("loaded again it is the same: %v, %v; it says %q", second == first, err, said)
	}
	if third, err := Load(dir, t.Errorf); err != nil || third != second {
		t.Errorf("loaded once closed it is another, %v", err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the file is %v, %v", info.Mode(), err)
	}
	if closeToOthers(filepath.Join(dir, "none"), t.Errorf) {
		t.Error("no file was open to others")
	}
}

func TestAFolderThatCannotBeWrittenHasNoToken(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(file, t.Errorf); err == nil {
		t.Error("a file is taken for the folder of courses")
	}
}

// A token written by mistake into a log or an error does not say itself.
func TestTheTokenDoesNotPrintItself(t *testing.T) {
	made, err := Load(t.TempDir(), t.Errorf)
	if err != nil {
		t.Fatal(err)
	}
	if said := fmt.Sprintf("%v %+v %#v %s %q", made, made, made, made, made); strings.Contains(said, made.Secret()) {
		t.Errorf("it prints %s", said)
	}
}

func TestWhoBringsTheTokenIsLetIn(t *testing.T) {
	key, other := Token{secret: random()}, Token{secret: random()}
	request := func(change func(*http.Request)) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		change(r)
		return r
	}
	named := func(value string) *http.Cookie { return &http.Cookie{Name: key.cookieName(), Value: value} }
	for what, c := range map[string]struct {
		change func(*http.Request)
		want   bool
	}{
		"nothing":                      {func(*http.Request) {}, false},
		"its cookie":                   {func(r *http.Request) { r.AddCookie(key.Cookie()) }, true},
		"its cookie after a wrong one": {func(r *http.Request) { r.AddCookie(named("x")); r.AddCookie(key.Cookie()) }, true},
		"another's cookie":             {func(r *http.Request) { r.AddCookie(other.Cookie()) }, false},
		"another's by its name":        {func(r *http.Request) { r.AddCookie(named(other.secret)) }, false},
		"its header":                   {func(r *http.Request) { key.Authorize(r.Header) }, true},
		"another's header":             {func(r *http.Request) { other.Authorize(r.Header) }, false},
		"a header of another scheme":   {func(r *http.Request) { r.Header.Set("Authorization", "Basic "+key.secret) }, false},
	} {
		if got := key.Allows(request(c.change)); got != c.want {
			t.Errorf("%s: %v, want %v", what, got, c.want)
		}
	}
	// The zero token lets nobody in, one that brings nothing among them.
	var none Token
	if none.Allows(request(func(r *http.Request) { none.Authorize(r.Header); r.AddCookie(none.Cookie()) })) || none.InAddress(httptest.NewRequest(http.MethodGet, "/?token=", nil)) {
		t.Error("the zero token lets in")
	}
	if key.cookieName() == other.cookieName() {
		t.Error("two graduses have one name of the cookie")
	}
}

func TestAKeyIsOfOneThing(t *testing.T) {
	key, other := Token{secret: random()}, Token{secret: random()}
	if once, again := key.Key("ide:a"), key.Key("ide:a"); once != again {
		t.Error("a key changes")
	}
	seen := map[string]bool{key.secret: true, other.secret: true}
	for _, made := range []string{key.Key("ide:a"), key.Key("ide:b"), other.Key("ide:a")} {
		if seen[made] || !written.MatchString(made) {
			t.Errorf("the key %q is not one of its own", made)
		}
		seen[made] = true
	}
}

func TestAKeyOpensItsOwnThing(t *testing.T) {
	a, b := Token{secret: random()}, Token{secret: random()}
	if !a.Opens("ide:x", a.Key("ide:x")) {
		t.Error("a key does not open what it is of")
	}
	for _, given := range []string{"", a.Key("ide:y"), b.Key("ide:x"), a.Secret(), a.Key("ide:x")[1:]} {
		if a.Opens("ide:x", given) {
			t.Errorf("%q opens it too", given)
		}
	}
	// A key made of no secret is one anybody can make.
	var none Token
	if none.Opens("ide:x", none.Key("ide:x")) {
		t.Error("the zero token opens")
	}
}
