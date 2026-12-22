package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/RyazanovAlexander/gradus/internal/kittest"
	"github.com/RyazanovAlexander/gradus/kits"
)

// The tiles are the kits given, in their order, each with its words in both languages and its
// picture whole.
func TestTheTilesAreTheKits(t *testing.T) {
	all := kittest.Kits(t)
	var out bytes.Buffer
	if err := write(&out, all); err != nil {
		t.Fatal(err)
	}
	var tiles []tile
	if err := json.Unmarshal(out.Bytes(), &tiles); err != nil {
		t.Fatal(err)
	}
	if len(tiles) != len(all) || len(tiles) < 2 {
		t.Fatalf("the tiles are %+v, want one for each of %d kits", tiles, len(all))
	}
	for i, kit := range all {
		got := tiles[i]
		picture, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(got.Picture, "data:image/svg+xml;base64,"))
		if err != nil || !strings.HasPrefix(got.Picture, "data:image/svg+xml;base64,") || !bytes.Equal(picture, kit.Picture) {
			t.Errorf("the picture of %s is %q, %v", kit.ID, got.Picture, err)
		}
		if got.ID != kit.ID || got.Name != kit.Name || got.Purpose.En != kit.Purpose.En || got.Purpose.Ru != kit.Purpose.Ru {
			t.Errorf("the tile %d is %+v, want %s", i, got, kit.ID)
		}
		var categories []category
		for _, c := range kit.Categories {
			categories = append(categories, category{ID: c.ID, Name: words{En: c.Name.En, Ru: c.Name.Ru}})
		}
		if !reflect.DeepEqual(got.Categories, categories) || len(categories) == 0 {
			t.Errorf("the categories of %s are %+v, want %+v", kit.ID, got.Categories, categories)
		}
	}
}

// The kits built into gradus are printed: the board draws those of the repository.
func TestTheKitsOfTheBinaryArePrinted(t *testing.T) {
	var out bytes.Buffer
	if err := write(&out, kits.Builtin); err != nil {
		t.Fatal(err)
	}
	var tiles []tile
	if err := json.Unmarshal(out.Bytes(), &tiles); err != nil || len(tiles) != len(kits.Builtin) {
		t.Errorf("the tiles are %s, %v", out.Bytes(), err)
	}
}

// failing fails every write.
type failing struct{}

func (failing) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestAWriteThatFailsIsAnError(t *testing.T) {
	if err := write(failing{}, kits.Builtin); err == nil {
		t.Error("a write that fails is no error")
	}
}
