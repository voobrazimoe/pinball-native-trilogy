package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fake is a game whose files are named after it: name.dat is a whole edition,
// name.1 and name.2 are its two parts. A file with "bad" in it fails the check.
func fake(name string) *Game {
	files := map[string]string{"Data": name + ".dat", "Data-1": name + ".1", "Data-2": name + ".2"}
	in := func(dir string) string {
		for edition, file := range files {
			if _, err := os.Stat(filepath.Join(dir, file)); err == nil {
				return edition
			}
		}
		return ""
	}
	return &Game{ID: name, Name: name,
		Editions: []Edition{{Dir: "Data", Name: name + " whole", Whole: true}, {Dir: "Data-1", Name: name + " 1"}, {Dir: "Data-2", Name: name + " 2"}},
		Found:    func(trail []string) string { return in(trail[len(trail)-1]) },
		Copy: func(trail []string, stage string) error {
			return os.CopyFS(stage, os.DirFS(trail[len(trail)-1]))
		},
		Check: func(dir string) error {
			b, err := os.ReadFile(filepath.Join(dir, files[in(dir)]))
			if err == nil && strings.Contains(string(b), "bad") {
				err = errors.New("bad files")
			}
			return err
		},
		Ready:   func(dir string) bool { return in(dir) != "" },
		Explain: func(string) error { return errors.New(name + ".dat is missing") },
	}
}

func put(t *testing.T, text string, path ...string) {
	t.Helper()
	name := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func library(t *testing.T) *Library {
	l := &Library{Root: t.TempDir(), Games: []*Game{fake("a"), fake("b"), fake("c")}}
	if err := l.Tidy(); err != nil {
		t.Fatal(err)
	}
	return l
}

func (l *Library) names() string {
	var all []string
	for _, g := range l.Games {
		for _, e := range l.Installed(g) {
			all = append(all, e.Name)
		}
	}
	return strings.Join(all, ", ")
}

func do(t *testing.T, l *Library, chosen string, replace bool, want ...*Game) []Result {
	t.Helper()
	if len(want) == 0 {
		want = l.Games
	}
	results, err := l.Import(context.Background(), chosen, want, replace, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range append(l.states(), l.Root) {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") || strings.HasSuffix(e.Name(), previousSuffix) {
				t.Errorf("left %s in %s", e.Name(), dir)
			}
		}
	}
	return results
}

// Any of the games, together or one after the other, from any depth.
func TestImportAnyGames(t *testing.T) {
	for set := range 8 {
		src := t.TempDir()
		var want []string
		for i, name := range []string{"a", "b", "c"} {
			if set&(1<<i) != 0 {
				put(t, "x", src, "games", name, name+".dat")
				want = append(want, name+" whole")
			}
		}
		together, single := library(t), library(t)
		results := do(t, together, src, false)
		for i, g := range single.Games {
			do(t, single, src, true, g)
			if missing := errors.Is(results[i].Err, ErrNotFound); missing != (set&(1<<i) == 0) {
				t.Errorf("set %d: %s: %v", set, g.ID, results[i].Err)
			}
		}
		for _, l := range []*Library{together, single} {
			if got := l.names(); got != strings.Join(want, ", ") {
				t.Errorf("set %d: %s", set, got)
			}
		}
	}
}

func TestEditions(t *testing.T) {
	l, src := library(t), t.TempDir()
	// both parts, each in a folder of its own
	put(t, "x", src, "one", "a.1")
	put(t, "x", src, "two", "a.2")
	// the whole edition holds what looks like the parts
	put(t, "x", src, "b", "b.dat")
	put(t, "x", src, "b", "sub", "b.1")
	do(t, l, src, false)
	if got := l.names(); got != "a 1, a 2, b whole" {
		t.Error(got)
	}
}

func TestKeepOrReplace(t *testing.T) {
	l, first, second := library(t), t.TempDir(), t.TempDir()
	put(t, "old", first, "a.dat")
	put(t, "new", second, "a.dat")
	put(t, "score", l.State(l.Games[0]), "scores")
	read := func() string {
		b, _ := os.ReadFile(filepath.Join(l.Root, "a", "Data", "a.dat"))
		return string(b)
	}
	do(t, l, first, false)
	if r := do(t, l, second, false); !r[0].Kept || read() != "old" {
		t.Errorf("kept %v, %q", r[0].Kept, read())
	}
	if r := do(t, l, second, true, l.Games[0]); r[0].Kept || read() != "new" {
		t.Errorf("not replaced: %q", read())
	}
	// what cannot be played does not replace what can
	put(t, "bad", second, "a.dat")
	if r := do(t, l, second, true, l.Games[0]); r[0].Err == nil || read() != "new" {
		t.Errorf("%v, %q", r[0].Err, read())
	}
	if b, _ := os.ReadFile(filepath.Join(l.Root, "a", "scores")); string(b) != "score" {
		t.Error("the high scores are gone")
	}
}

func TestBadCopyGivesWay(t *testing.T) {
	l, src := library(t), t.TempDir()
	put(t, "bad", src, "1", "a.dat")
	put(t, "good", src, "2", "a.dat")
	if r := do(t, l, src, false); r[0].Err != nil || len(r) != 3 {
		t.Error(r)
	}
}

func TestRefusals(t *testing.T) {
	l := library(t)
	if r := do(t, l, t.TempDir(), true, l.Games[0]); r[0].Err == nil || r[0].Err.Error() != "a.dat is missing" {
		t.Error(r[0].Err)
	}
	if _, err := l.Import(context.Background(), l.State(l.Games[0]), l.Games, false, func(string) {}); err == nil {
		t.Error("imports from itself")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := l.Import(ctx, t.TempDir(), l.Games, false, func(string) {}); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	// a portable library in the chosen folder is not a source
	src := t.TempDir()
	l.Root = filepath.Join(src, "userdata")
	put(t, "x", l.Root, "a", "Data", "a.dat")
	put(t, "x", src, "b.dat")
	if r := do(t, l, src, false); !errors.Is(r[0].Err, ErrNotFound) || r[1].Err != nil {
		t.Error(r)
	}
}

// A program that was ended in the middle of an import.
func TestTidy(t *testing.T) {
	l := library(t)
	put(t, "x", l.Root, "a", "Data.previous", "a.dat")
	put(t, "x", l.Root, "b", "Data", "b.dat")
	put(t, "x", l.Root, "b", "Data.previous", "b.dat")
	put(t, "x", l.Root, "b", ".import-1", "b.dat")
	put(t, "x", l.Root, ".original-1", "b.dat")
	if err := l.Tidy(); err != nil {
		t.Fatal(err)
	}
	if got := l.names(); got != "a whole, b whole" {
		t.Error(got)
	}
	for _, gone := range []string{"b/Data.previous", "b/.import-1", ".original-1"} {
		if _, err := os.Stat(filepath.Join(l.Root, gone)); err == nil {
			t.Error(gone, "is still there")
		}
	}
}
