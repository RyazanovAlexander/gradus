package kits

import (
	"bytes"
	"slices"
	"unicode/utf8"

	"github.com/RyazanovAlexander/gradus/internal/language"
)

// Card is what the learner is shown of a kit of their own before they confirm it (DECISIONS.md, entry
// 45), and the hash of the files it was made of, which the confirmation names. It is data alone, its
// words in both languages of the interface, so that a journal may keep it and draw it with no files.
type Card struct {
	ID      string         `json:"id"`
	Hash    string         `json:"hash"`
	Name    string         `json:"name"`
	Purpose language.Words `json:"purpose"`
	// Picture is the kit's picture, SVG, as ReadPicture checked it.
	Picture string `json:"picture"`
	// Commands are what the model will run, each for LimitSeconds at most, 0 with no command.
	Commands     []Command `json:"commands"`
	LimitSeconds int       `json:"limitSeconds"`
	// Hosts are what the build downloads and from where, as the kit says it: null if the kit does not
	// say, and [] if it says that there is nothing.
	Hosts []Host `json:"hosts"`
	Build Build  `json:"build"`
	// Widen are the names that widen the boundary of the kit's container, which gradus says in its own
	// words, in its order; [] for none.
	Widen []Widening `json:"widen"`
	// Files are the files of the kit, its Dockerfile first.
	Files []CardFile `json:"files"`
	// Replaces is the version these files take the place of, and what differs from it: of a kit in the
	// learner's folder, the one they confirmed before, null for a kit never confirmed and for one
	// confirmed as it is; of a draft, the kit in the learner's folder, confirmed or not, null for none and
	// for one of the very same files.
	Replaces *Replaced `json:"replaces"`
}

// CardFile is a file of a kit as its card lists it: by its path, with its size in bytes and its
// sha256; whether it is text, which the card opens; and whether that text holds characters that are not
// seen, so that it may read otherwise than it is.
type CardFile struct {
	Path   string `json:"path"`
	Size   int    `json:"size"`
	Hash   string `json:"hash"`
	Text   bool   `json:"text"`
	Unseen bool   `json:"unseen"`
}

// Replaced is the version replaced, by its hash, whether the learner had confirmed it, and the paths of
// the files that differ, each [] for none.
type Replaced struct {
	Hash         string   `json:"hash"`
	WasConfirmed bool     `json:"confirmed"`
	Added        []string `json:"added"`
	Changed      []string `json:"changed"`
	Removed      []string `json:"removed"`
}

// Card is the card of the kit; the zero Card if gradus cannot read it.
func (o Own) Card() Card {
	if o.Err != nil {
		return Card{}
	}
	card := Card{
		ID: o.ID, Hash: o.Hash, Name: o.Kit.Name, Purpose: o.Kit.Purpose, Picture: string(o.Kit.Picture),
		Commands: o.Kit.Commands.Said(), LimitSeconds: o.Kit.Commands.LimitSeconds(),
		Hosts: o.Kit.Hosts, Build: o.Kit.Build, Widen: o.Kit.Container.Widened(),
	}
	for _, file := range o.Files {
		text := isText(file.Content)
		each := CardFile{Path: file.Path, Size: len(file.Content), Hash: fileHash(file), Text: text, Unseen: text && unseen(file.Content)}
		if file.Path == imageFolder+"/"+dockerfile {
			card.Files = slices.Insert(card.Files, 0, each)
		} else {
			card.Files = append(card.Files, each)
		}
	}
	if o.mark.Hash != "" && o.mark.Hash != o.Hash {
		card.Replaces = since(o.mark.Files, card.Files)
		card.Replaces.Hash, card.Replaces.WasConfirmed = o.mark.Hash, true
	}
	return card
}

// since is how the files differ from those of the version before, given by the sha256 of each.
func since(before map[string]string, files []CardFile) *Replaced {
	r := &Replaced{Added: []string{}, Changed: []string{}, Removed: []string{}}
	now := map[string]bool{}
	for _, file := range files {
		now[file.Path] = true
		switch was, found := before[file.Path]; {
		case !found:
			r.Added = append(r.Added, file.Path)
		case was != file.Hash:
			r.Changed = append(r.Changed, file.Path)
		}
	}
	for path := range before {
		if !now[path] {
			r.Removed = append(r.Removed, path)
		}
	}
	slices.Sort(r.Removed)
	return r
}

// Texts are the contents of the kit's files that are text, by their paths: what the card opens.
func (o Own) Texts() map[string]string {
	texts := map[string]string{}
	for _, file := range o.Files {
		if isText(file.Content) {
			texts[file.Path] = string(file.Content)
		}
	}
	return texts
}

func isText(content []byte) bool {
	return utf8.Valid(content) && !bytes.ContainsRune(content, 0)
}

// unseen says whether the text, of any number of lines, holds a character that is notSeen — but for the
// end of a line, for the tab, and the mark of the byte order an editor may write first.
func unseen(content []byte) bool {
	content = bytes.TrimPrefix(content, []byte("\xef\xbb\xbf"))
	content = bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n"))
	return bytes.ContainsFunc(content, func(c rune) bool {
		return c != '\n' && c != '\t' && notSeen(c)
	})
}
