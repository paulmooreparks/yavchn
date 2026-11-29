// Command termscan checks commits that are not yet public against the
// private list of forbidden terms (internal/termscan). The guard test
// reads tracked files only, so it cannot see a commit message, or a term
// that one commit added and a later one removed; both stay in the public
// history once pushed. termscan reads every commit's message and patch in
// the ranges it is given. Each range must start at a commit that is
// already public, such as origin/main.
//
//	go run ./tools/termscan -list <file> origin/main..HEAD
//
// It prints where each match is and which entry of the list matched, never
// the matched words. It exits 1 when anything matched and 2 when it could
// not finish. The contents of binary files are not read, as git prints no
// patch for them.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/paulmooreparks/yavchn/internal/termscan"
)

func main() {
	list := flag.String("list", os.Getenv(termscan.EnvVar), "the private list of terms")
	flag.Parse()
	if *list == "" || flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: termscan -list <file> <range>...   (the list defaults to "+termscan.EnvVar+")")
		os.Exit(2)
	}
	patterns, err := termscan.Load(*list)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	commits, err := commitsIn(flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	hits := 0
	for _, c := range commits {
		message, err := git("show", "-s", "--format=%B", c)
		if err == nil {
			var patch string
			patch, err = git("show", "--format=", "--no-color", "--no-ext-diff", "-m", "--first-parent", "-p", c)
			if err == nil {
				for _, hit := range scanCommit(c[:9], message, patch, patterns) {
					fmt.Println(hit)
					hits++
				}
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	fmt.Printf("commits: %d, hits: %d\n", len(commits), hits)
	if hits > 0 {
		os.Exit(1)
	}
}

func git(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return string(out), nil
}

// commitsIn lists the commits in the ranges, each once.
func commitsIn(ranges []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, r := range ranges {
		list, err := git("rev-list", r, "--")
		if err != nil {
			return nil, fmt.Errorf("%s is not a range git can list", r)
		}
		for _, c := range strings.Fields(list) {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	return out, nil
}

var hunkRE = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

// scanCommit reports the matches in one commit's message and in the lines
// its patch adds, each with its file and its line number in the new file.
// Removed lines and lines the commit left alone are not read. Each was
// added by some earlier commit: one in the range, which is reported there,
// or one already public, which a push cannot make more public. Reading
// removed lines would also make it impossible to push the commit that
// takes a term out.
func scanCommit(short, message, patch string, patterns []*regexp.Regexp) []string {
	var hits []string
	for i, line := range strings.Split(message, "\n") {
		for _, n := range termscan.Terms(line, patterns) {
			hits = append(hits, fmt.Sprintf("commit %s, message line %d: term %d of the list", short, i+1, n))
		}
	}
	file := ""
	newLine := 0
	inHunk := false
	for _, line := range strings.Split(patch, "\n") {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			inHunk = false
			file = strings.TrimPrefix(line, "diff --git ")
			for _, n := range termscan.Terms(line, patterns) {
				hits = append(hits, fmt.Sprintf("commit %s, the path of a changed file: term %d of the list", short, n))
			}
		case !inHunk && strings.HasPrefix(line, "+++ "):
			if p := strings.TrimPrefix(line, "+++ b/"); p != line {
				file = p
			}
		case !inHunk && strings.HasPrefix(line, "--- "):
			if p := strings.TrimPrefix(line, "--- a/"); p != line {
				file = p
			}
		case strings.HasPrefix(line, "@@"):
			if m := hunkRE.FindStringSubmatch(line); m != nil {
				newLine, _ = strconv.Atoi(m[1])
				inHunk = true
			}
		case inHunk && strings.HasPrefix(line, "+"):
			for _, n := range termscan.Terms(line[1:], patterns) {
				hits = append(hits, fmt.Sprintf("commit %s, %s:%d (added): term %d of the list", short, file, newLine, n))
			}
			newLine++
		case inHunk && strings.HasPrefix(line, "-"):
		case inHunk && strings.HasPrefix(line, " "):
			newLine++
		case !inHunk:
			// Renames, modes and the other header lines name paths too.
			for _, n := range termscan.Terms(line, patterns) {
				hits = append(hits, fmt.Sprintf("commit %s, a header line of %s: term %d of the list", short, safe(file, patterns), n))
			}
		}
	}
	return hits
}

// safe keeps a file's name out of a report when the name itself matches.
func safe(file string, patterns []*regexp.Regexp) string {
	if len(termscan.Terms(file, patterns)) > 0 {
		return "a file whose path matches"
	}
	return file
}
