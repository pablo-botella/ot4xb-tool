package compile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExpandSourcesOrder(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"b.cpp", "a.cpp", "x.h", "ch/z.ch", "ch/a.ch", "ch/notes.txt"} {
		p := filepath.Join(dir, n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	var warns []string
	got, err := ExpandSources([]string{
		filepath.Join(dir, "missing/*.*"),
		filepath.Join(dir, "b.cpp"),
		filepath.Join(dir, "*.cpp"),
		filepath.Join(dir, "ch/z.ch"),
		filepath.Join(dir, "ch/*.*"),
		filepath.Join(dir, "*.h"),
	}, func(m string) { warns = append(warns, m) })
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"b.cpp", "a.cpp", "ch/z.ch", "ch/a.ch", "ch/notes.txt", "x.h"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if filepath.ToSlash(got[i]) != filepath.ToSlash(filepath.Join(dir, want[i])) {
			t.Fatalf("at %d: got %s, want %s (all: %v)", i, got[i], want[i], got)
		}
	}
	if len(warns) != 1 {
		t.Fatalf("warnings: %v", warns)
	}
	if _, err := ExpandSources([]string{filepath.Join(dir, "missing/*.*")}, nil); err == nil {
		t.Fatal("nil warn must make an empty pattern an error")
	}
}

// TestExpandSourcesFolderFirst: among the files of one folder the one named
// after the folder goes first - the main file of an example, the one that
// holds the header of a topic the other files continue - both for a glob and
// for a directory.
func TestExpandSourcesFolderFirst(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"xml-tree-view/TXmlArray.prg", "xml-tree-view/XmlLite.prg", "xml-tree-view/xml-tree-view.prg",
		"cpu-count/cpu-count.prg", "cpu-count/a.prg", "cpu-count/data.txt"} {
		p := filepath.Join(dir, filepath.FromSlash(n))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	rel := func(paths []string) string {
		var out []string
		for _, p := range paths {
			r, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(r))
		}
		return strings.Join(out, " ")
	}
	got, err := ExpandSources([]string{filepath.Join(dir, "*", "*.prg")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := "cpu-count/cpu-count.prg cpu-count/a.prg xml-tree-view/xml-tree-view.prg xml-tree-view/TXmlArray.prg xml-tree-view/XmlLite.prg"; rel(got) != want {
		t.Errorf("glob:\n got %s\nwant %s", rel(got), want)
	}
	got, err = ExpandSources([]string{dir}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := "cpu-count/cpu-count.prg cpu-count/a.prg xml-tree-view/xml-tree-view.prg xml-tree-view/TXmlArray.prg xml-tree-view/XmlLite.prg"; rel(got) != want {
		t.Errorf("dir:\n got %s\nwant %s", rel(got), want)
	}
}
