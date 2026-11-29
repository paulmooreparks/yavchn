package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestScanCommit(t *testing.T) {
	patterns := []*regexp.Regexp{regexp.MustCompile(`(?i)\bsecret-one\b`), regexp.MustCompile(`(?i)secret two`)}
	message := "Tidy the notes\n\nThis mentions Secret-One by mistake.\n"
	patch := strings.Join([]string{
		"diff --git a/docs/a.md b/docs/a.md",
		"index 1111111..2222222 100644",
		"--- a/docs/a.md",
		"+++ b/docs/a.md",
		"@@ -10,4 +10,4 @@ heading",
		" kept, with secret two in a line the commit left alone",
		"-old text with secret-one",
		"+new text",
		"+--- a line that looks like a header, with secret two",
		" kept",
		"diff --git a/secret two.txt b/secret two.txt",
		"new file mode 100644",
		"--- /dev/null",
		"+++ b/secret two.txt",
		"@@ -0,0 +1 @@",
		"+clean",
		"",
	}, "\n")
	got := strings.Join(scanCommit("abc123456", message, patch, patterns), "\n")
	want := strings.Join([]string{
		"commit abc123456, message line 3: term 1 of the list",
		"commit abc123456, docs/a.md:12 (added): term 2 of the list",
		"commit abc123456, the path of a changed file: term 2 of the list",
	}, "\n")
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if strings.Contains(strings.ToLower(got), "secret") {
		t.Error("the report repeats a matched word")
	}
	if hits := scanCommit("abc123456", "Tidy the notes\n", "", patterns); len(hits) != 0 {
		t.Errorf("a clean commit was reported: %v", hits)
	}
}
