package termscan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	list := filepath.Join(dir, "terms.txt")
	writeFile(t, list, "# a comment\n\n\\bsecret-one\\b\nSecret Two\n")
	patterns, err := Load(list)
	if err != nil || len(patterns) != 2 {
		t.Fatalf("got %d terms, %v", len(patterns), err)
	}
	writeFile(t, list, "# nothing but a comment\n")
	if _, err := Load(list); err == nil {
		t.Error("an empty list loaded, and it would pass anything")
	}
	writeFile(t, list, "fine\nbroken(private\n")
	if _, err := Load(list); err == nil || !strings.Contains(err.Error(), "line 2") || strings.Contains(err.Error(), "private") {
		t.Errorf("a broken line must be reported by number, without its text: %v", err)
	}
	if _, err := Load(filepath.Join(dir, "absent.txt")); err == nil {
		t.Error("a missing list loaded")
	}
}

// A match anywhere in a tracked file stops the check: in its text, in its
// path, in a copied library and in a minified script, in any letter case.
// The report says where and which entry, and never the matched word.
func TestFiles(t *testing.T) {
	dir := t.TempDir()
	list := filepath.Join(dir, "terms.txt")
	writeFile(t, list, "\\bsecret-one\\b\nsecret two\n")
	patterns, err := Load(list)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "repo")
	writeFile(t, filepath.Join(root, "clean.md"), "nothing here\nsecret-oneness is a longer word\n")
	writeFile(t, filepath.Join(root, "doc.md"), "first line\nit says SECRET-ONE here\n")
	writeFile(t, filepath.Join(root, "src/static/pudl/min/lib.min.js"), "var a='Secret Two';")
	writeFile(t, filepath.Join(root, "notes/secret two.txt"), "plain\n")
	writeFile(t, filepath.Join(root, "image.bin"), "secret-one\x00binary")

	got := Files(root, []string{"clean.md", "doc.md", "src/static/pudl/min/lib.min.js", "notes/secret two.txt", "image.bin", "gone.txt"}, patterns)
	want := []string{
		"doc.md:2: term 1 of the list",
		"src/static/pudl/min/lib.min.js:1: term 2 of the list",
		"notes/secret two.txt: the path matches term 2 of the list",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, line := range got {
		if strings.Contains(strings.ToLower(strings.TrimPrefix(line, "notes/secret two.txt")), "secret") {
			t.Errorf("the report repeats a matched word: %s", line)
		}
	}
}
