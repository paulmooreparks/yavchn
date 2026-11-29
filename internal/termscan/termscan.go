// Package termscan matches text against the private list of terms that
// must never appear in this public repository: the removal register's
// identifiers, requesters' details and the hosting values. The list is a
// file outside the repository, one Go regular expression per line, matched
// without regard to case; tools/termlist writes it. Nothing here prints a
// matched word, only where it was and which entry of the list matched.
package termscan

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// EnvVar is the environment variable that says where the list is.
const EnvVar = "YAVCHN_FORBIDDEN_TERMS"

// Load reads the list. Blank lines and lines that start with # are
// skipped. A list with no terms is an error, since it would pass anything.
func Load(path string) ([]*regexp.Regexp, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out []*regexp.Regexp
	for n, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		re, err := regexp.Compile("(?i)" + line)
		if err != nil {
			// The expression is private, so the error leaves it out.
			return nil, fmt.Errorf("%s: line %d is not a regular expression", path, n+1)
		}
		out = append(out, re)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s lists no terms", path)
	}
	return out, nil
}

// Terms returns the numbers, counted from one, of the list's entries that
// match the text.
func Terms(text string, patterns []*regexp.Regexp) []int {
	var out []int
	for i, re := range patterns {
		if re.MatchString(text) {
			out = append(out, i+1)
		}
	}
	return out
}

// Files reports every match in the given files, which are relative to
// root, as "file:line: term N of the list". A file's path is checked as
// well as its text. A file with a NUL byte in it is taken to be binary and
// only its path is checked. No path is exempt.
func Files(root string, files []string, patterns []*regexp.Regexp) []string {
	var found []string
	for _, f := range files {
		slash := filepath.ToSlash(f)
		for _, n := range Terms(slash, patterns) {
			found = append(found, fmt.Sprintf("%s: the path matches term %d of the list", slash, n))
		}
		data, err := os.ReadFile(filepath.Join(root, f))
		if err != nil || bytes.IndexByte(data, 0) >= 0 {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			for _, n := range Terms(line, patterns) {
				found = append(found, fmt.Sprintf("%s:%d: term %d of the list", slash, i+1, n))
			}
		}
	}
	return found
}
