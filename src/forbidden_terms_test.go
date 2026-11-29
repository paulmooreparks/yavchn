package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/paulmooreparks/yavchn/internal/termscan"
)

// This repository is public, and YAVCHN handles removal requests, so the
// removal register's identifiers, requesters' details and the hosting
// values must never be in it. The test reads the private list of them from
// the file YAVCHN_FORBIDDEN_TERMS gives and fails on any match in a
// tracked file.
//
// Without the variable the test skips, and a plain go test then prints
// only "ok". Run it through check.ps1, which refuses to run without the
// variable and fails when it sees a skip. The test reads tracked files
// only, so run it after git add.
func TestNoForbiddenTermsInTrackedFiles(t *testing.T) {
	path := os.Getenv(termscan.EnvVar)
	if path == "" {
		t.Skip(termscan.EnvVar + " is not set, so nothing was checked; run check.ps1")
	}
	patterns, err := termscan.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	rootOut, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatalf("finding the repository: %v", err)
	}
	root := strings.TrimSpace(string(rootOut))
	out, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		t.Fatalf("listing tracked files: %v", err)
	}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		t.Fatal("git listed no tracked files")
	}
	for _, hit := range termscan.Files(root, files, patterns) {
		t.Error(hit)
	}
}
