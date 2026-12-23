// Package token is gradus's token (DECISIONS.md, entry 46): a secret of the folder of courses, by which
// gradus tells the learner from another user of the same machine, whose programs reach its port too.
// The learner brings it once, in the address gradus prints, and their browser keeps it in a cookie;
// gradus mcp and a script send it in a header. It is no account and no sign-in, and has nothing of the
// learner's sign-in to a model.
package token

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/disk"
	"github.com/RyazanovAlexander/gradus/internal/journal"
)

// FileName is the file of the token in the folder of courses, readable by its owner alone. It outlives
// gradus, so that a start of it anew leaves the pages open in the browser as they are; with the file
// deleted, the next start makes another token. The list of the courses takes folders alone, so it is
// not taken for a course.
const FileName = "token"

// Param is the parameter of the address gradus prints that holds the token.
const Param = "token"

// size is the number of random bytes of a token, which it writes in hex.
const size = 32

// written is a token as gradus writes it, and nothing else is one.
var written = regexp.MustCompile(`^[0-9a-f]{64}$`)

// cookieAge is how long the browser keeps the cookie, in seconds: 400 days, the most Chrome keeps one.
const cookieAge = 400 * 24 * 60 * 60

// Token is the token of a folder of courses. The zero Token lets nobody in. It does not print itself:
// what writes it asks for Secret.
type Token struct{ secret string }

// String says that it is a token, and not which, so that none comes into a log.
func (Token) String() string { return "the token of gradus" }

// GoString is String.
func (t Token) GoString() string { return t.String() }

// Secret is the token itself, for the address gradus prints.
func (t Token) Secret() string { return t.secret }

// Load is the token of the folder of courses: the one its file holds, or, with no file, or one that
// holds no token, a new one, written there, the folder made if it is not there. Two graduses of one
// folder that start at once have one token. A file others may read is closed to them, and its token,
// which they may have read, replaced by a new one; of a file that stays open, on a file system with no
// such modes, the token is kept. says is told of both.
func Load(dir string, says func(format string, args ...any)) (Token, error) {
	if err := os.MkdirAll(dir, journal.DirMode); err != nil {
		return Token{}, err
	}
	unlock, _ := disk.LockFolder(dir, true)
	defer unlock()
	t, err := Read(dir)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errNoToken) {
		t = Token{secret: random()}
		err = disk.Replace(filepath.Join(dir, FileName), []byte(t.secret+"\n"))
	}
	if err != nil {
		return Token{}, err
	}
	path := filepath.Join(dir, FileName)
	if closeToOthers(path, says) {
		t = Token{secret: random()}
		if err := disk.Replace(path, []byte(t.secret+"\n")); err != nil {
			return Token{}, err
		}
		says("gradus: other users of this machine could read %s, so its token is a new one: open the address printed here in your browser again", path)
	}
	return t, nil
}

// errNoToken is a file of the token that holds none.
var errNoToken = errors.New("it holds no token of gradus")

// Read is the token the file of the folder of courses holds; it writes nothing.
func Read(dir string) (Token, error) {
	path := filepath.Join(dir, FileName)
	content, err := os.ReadFile(path)
	if err != nil {
		return Token{}, err
	}
	secret := strings.TrimSpace(string(content))
	if !written.MatchString(secret) {
		return Token{}, fmt.Errorf("%s: %w", path, errNoToken)
	}
	return Token{secret: secret}, nil
}

// random is a new token. crypto/rand never fails: it ends the program instead.
func random() string {
	secret := make([]byte, size)
	_, _ = rand.Read(secret)
	return hex.EncodeToString(secret)
}

// others are the bits of a mode that let anyone but the owner at a file.
const others = 0o077

// closeToOthers leaves the file to its owner alone, says whether it was open to others and is closed
// now, and tells says if it cannot close it. The modes of Windows say nothing of who may read a file
// there: the learner's profile, where the courses lie, is theirs.
func closeToOthers(path string, says func(format string, args ...any)) bool {
	open := func() bool {
		info, err := os.Stat(path)
		return err == nil && info.Mode().Perm()&others != 0
	}
	if runtime.GOOS == "windows" || !open() {
		return false
	}
	_ = os.Chmod(path, 0o600)
	if open() {
		says("gradus: %s can be read by other users of this machine, who can then open gradus: its file system keeps no modes of files; choose another folder with -courses", path)
		return false
	}
	return true
}

// is says whether given is the token. The time it takes says nothing of where the two differ.
func (t Token) is(given string) bool {
	return t.secret != "" && subtle.ConstantTimeCompare([]byte(given), []byte(t.secret)) == 1
}

// cookieName is the name of the cookie. A browser keeps the cookies of 127.0.0.1 for all its ports at
// once, so two graduses of two folders name theirs apart, by the start of a hash of the token, which
// gives nothing of it; those of one folder, whose token is one, share the cookie.
func (t Token) cookieName() string {
	sum := sha256.Sum256([]byte(t.secret))
	return "gradus_" + hex.EncodeToString(sum[:4])
}

// Cookie is the cookie by which the browser brings the token from then on: to this host alone, never
// with a request another site makes, and out of reach of a script.
func (t Token) Cookie() *http.Cookie {
	return &http.Cookie{
		Name:     t.cookieName(),
		Value:    t.secret,
		Path:     "/",
		MaxAge:   cookieAge,
		HttpOnly: true,
		// Not Secure: gradus is plain HTTP, on the loopback alone, and not every browser keeps such a
		// cookie from there.
		SameSite: http.SameSiteStrictMode,
	}
}

// bearer begins the header Authorization that holds the token.
const bearer = "Bearer "

// Authorize puts the token into the headers of a request to gradus.
func (t Token) Authorize(header http.Header) {
	header.Set("Authorization", bearer+t.secret)
}

// InAddress says whether the address of the request holds the token, as the one gradus prints does.
func (t Token) InAddress(r *http.Request) bool {
	return t.is(r.URL.Query().Get(Param))
}

// Allows says whether the request brings the token, in its cookie or in the header Authorization. One
// in the address does not count: an address is written down in more places than a header.
func (t Token) Allows(r *http.Request) bool {
	if given, ok := strings.CutPrefix(r.Header.Get("Authorization"), bearer); ok && t.is(given) {
		return true
	}
	for _, cookie := range r.CookiesNamed(t.cookieName()) {
		if t.is(cookie.Value) {
			return true
		}
	}
	return false
}

// Key is a key of its own for what of names, as the IDE of a course: the same as long as the token is,
// and it gives neither the token nor the key of anything else.
func (t Token) Key(of string) string {
	mac := hmac.New(sha256.New, []byte(t.secret))
	_, _ = mac.Write([]byte(of))
	return hex.EncodeToString(mac.Sum(nil))
}

// Opens says whether given is the key of what of names. The zero Token has no key, and the time it
// takes says nothing of where the two differ.
func (t Token) Opens(of, given string) bool {
	return t.secret != "" && subtle.ConstantTimeCompare([]byte(given), []byte(t.Key(of))) == 1
}
