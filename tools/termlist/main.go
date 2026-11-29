// Command termlist writes the private list of forbidden terms that the
// guard test and tools/termscan read (internal/termscan). It holds no
// private value itself; it builds the list from three private inputs:
//
//   - the removal register, in a local clone of its private repository.
//     Every line the register has ever held, on every branch, gives a
//     term, so a removal still waiting for approval and a removal later
//     lifted are both covered;
//   - the infrastructure terms, a file kept in that same repository;
//   - the requester terms, a file kept only on the operator's machine,
//     which may be absent.
//
// The two term files hold one Go regular expression per line, with blank
// lines and # comments skipped. termlist fetches the clone first and
// stops if the fetch fails, since a stale list would pass quietly. It
// prints counts and never a term.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/paulmooreparks/yavchn/internal/termscan"
)

func main() {
	out := flag.String("out", os.Getenv(termscan.EnvVar), "the list to write")
	repo := flag.String("repo", envOr("YAVCHN_REMOVALS_REPO", filepath.Join("..", "yavchn-removals")), "the local clone of the removal register's repository")
	register := flag.String("register", "removals.txt", "the register's file in that repository")
	infra := flag.String("infra", "infrastructure-terms.txt", "the infrastructure terms' file in that repository")
	requester := flag.String("requester", "", "the requester terms' file (default: requester-terms.txt beside the list)")
	addresses := flag.Bool("addresses", true, "list the hosts and article addresses in the register")
	fetch := flag.Bool("fetch", true, "fetch the clone first")
	flag.Parse()
	if *out == "" {
		fail(errors.New("no list to write: set " + termscan.EnvVar + " or give -out"))
	}
	if *requester == "" {
		*requester = filepath.Join(filepath.Dir(*out), "requester-terms.txt")
	}
	if *fetch {
		if err := exec.Command("git", "-C", *repo, "fetch", "--quiet", "--all").Run(); err != nil {
			fail(fmt.Errorf("fetching %s failed, so the list was not written: %w", *repo, err))
		}
	}

	terms := map[string]bool{}
	count := func(label string, add func() error) {
		before := len(terms)
		if err := add(); err != nil {
			fail(fmt.Errorf("%s: %w", label, err))
		}
		fmt.Printf("%s: %d terms\n", label, len(terms)-before)
	}
	short := 0
	count("removal register", func() error {
		versions, err := everyVersion(*repo, *register)
		if err != nil {
			return err
		}
		if len(versions) == 0 {
			return errors.New("the repository has no version of " + *register)
		}
		for _, text := range versions {
			for _, line := range lines(text) {
				term, value, err := registerTerm(line, *addresses)
				if err != nil {
					return err
				}
				if term != "" && !terms[term] {
					terms[term] = true
					if len(value) < 6 {
						short++
					}
				}
			}
		}
		return nil
	})
	if short > 0 {
		fmt.Printf("removal register: %d identifiers are shorter than 6 characters and may match ordinary text\n", short)
	}
	count("infrastructure terms", func() error {
		versions, err := everyVersion(*repo, *infra)
		if err != nil {
			return err
		}
		if len(versions) == 0 {
			fmt.Println("infrastructure terms: no branch of the repository has " + *infra + " yet")
		}
		for _, text := range versions {
			if err := addExpressions(terms, text); err != nil {
				return err
			}
		}
		return nil
	})
	count("requester terms", func() error {
		data, err := os.ReadFile(*requester)
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("requester terms: " + *requester + " does not exist")
			return nil
		}
		if err != nil {
			return err
		}
		return addExpressions(terms, string(data))
	})
	if len(terms) == 0 {
		fail(errors.New("no terms were found, so the list was not written"))
	}

	sorted := make([]string, 0, len(terms))
	for t := range terms {
		sorted = append(sorted, t)
	}
	sort.Strings(sorted)
	body := "# Written by tools/termlist. Private: never commit, quote or paste this file.\n" + strings.Join(sorted, "\n") + "\n"
	if err := os.MkdirAll(filepath.Dir(*out), 0o700); err != nil {
		fail(err)
	}
	if err := os.WriteFile(*out, []byte(body), 0o600); err != nil {
		fail(err)
	}
	fmt.Printf("wrote %d terms to %s\n", len(sorted), *out)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "termlist:", err)
	os.Exit(2)
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

// everyVersion returns the file's text in every commit that changed it, on
// every branch the clone knows.
func everyVersion(repo, file string) ([]string, error) {
	out, err := exec.Command("git", "-C", repo, "rev-list", "--all", "--", file).Output()
	if err != nil {
		return nil, fmt.Errorf("listing the history of %s in %s: %w", file, repo, err)
	}
	var versions []string
	for _, commit := range strings.Fields(string(out)) {
		text, err := exec.Command("git", "-C", repo, "show", commit+":"+file).Output()
		if err != nil {
			continue // the commit that deleted the file has no version of it
		}
		versions = append(versions, string(text))
	}
	return versions, nil
}

func lines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

func addExpressions(terms map[string]bool, text string) error {
	for i, line := range lines(text) {
		if _, err := regexp.Compile(line); err != nil {
			return fmt.Errorf("entry %d is not a regular expression", i+1)
		}
		terms[line] = true
	}
	return nil
}

// registerTerm turns one line of the register (src/register.go gives the
// kinds) into an expression that matches its identifier as a whole word,
// and returns the identifier beside it. A host or an article's address is
// left out when addresses is false. A line of a kind termlist does not
// know is an error, so a new kind can never go unlisted.
func registerTerm(line string, addresses bool) (term, value string, err error) {
	f := strings.Fields(line)
	switch {
	case len(f) == 3 && (f[0] == "item" || f[0] == "author"):
		value = f[2]
	case len(f) == 2 && f[0] == "article-hash":
		value = f[1]
	case len(f) == 2 && f[0] == "host":
		if !addresses {
			return "", "", nil
		}
		value = strings.TrimPrefix(strings.ToLower(f[1]), "www.")
	case len(f) == 2 && f[0] == "article":
		if !addresses {
			return "", "", nil
		}
		value = f[1]
		for _, scheme := range []string{"https://", "http://"} {
			value = strings.TrimPrefix(value, scheme)
		}
		value = strings.TrimRight(strings.TrimPrefix(value, "www."), "/")
	default:
		return "", "", errors.New("the register has a line of a kind termlist does not know")
	}
	if value == "" {
		return "", "", errors.New("the register has a line with no identifier")
	}
	return wholeWord(value), value, nil
}

var wordChar = regexp.MustCompile(`^[0-9A-Za-z_]$`)

// wholeWord quotes a value and puts a word boundary at each end that is a
// letter, a digit or an underscore, so 12345 does not match in 9123456.
func wholeWord(value string) string {
	term := regexp.QuoteMeta(value)
	if wordChar.MatchString(value[:1]) {
		term = `\b` + term
	}
	if wordChar.MatchString(value[len(value)-1:]) {
		term += `\b`
	}
	return term
}
