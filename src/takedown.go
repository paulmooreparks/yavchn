package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
)

// The reader's exclusions: articles whose publishers asked YAVCHN not to
// show a readable copy, as the terms of use promise. An exclusion is one
// article's address or a whole site, a host that also covers its
// subdomains. The reader neither fetches nor serves an excluded article,
// and a new exclusion deletes the copies already cached. The story and its
// discussion stay, with a link to the article on its own site.
//
// Exclusions are article, host and article-hash lines in the removal
// register (register.go). The takedown command only reads:
//
//	/yavchn takedown list                          the register in force
//	/yavchn takedown export                        the old database exclusions, as register lines
//	/yavchn takedown author audit hn|lobsters NAME copies mentioning an account
//
// reader_exclusions held the publisher exclusions the old takedown add
// command made. It is read once, to make a database's first register, and
// never written.

const takedownSchema = `
CREATE TABLE IF NOT EXISTS reader_exclusions (
  pattern  TEXT PRIMARY KEY,
  added_at INTEGER NOT NULL
);
`

var errExcluded = errors.New("excluded at the publisher's request")

// exclusionPattern turns an article's address or a site's host into the
// key it is stored under: "url:" and the address without its scheme or
// fragment, or "host:" and the host without a leading www.
func exclusionPattern(target string) (string, error) {
	target = strings.TrimSpace(target)
	if !strings.Contains(target, "://") {
		host := strings.ToLower(strings.TrimSuffix(target, "."))
		host = strings.TrimPrefix(host, "www.")
		if host == "" || strings.ContainsAny(host, "/?#@: ") {
			return "", fmt.Errorf("%q is neither an address nor a host", target)
		}
		return "host:" + host, nil
	}
	key, err := articleAddress(target)
	if err != nil {
		return "", err
	}
	return "url:" + key, nil
}

// articleAddress is an address as exclusions compare it: http and https
// alike, the host in lower case and without www., no fragment, and no
// trailing slash on the path.
func articleAddress(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", fmt.Errorf("%q is not an http or https address", raw)
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	key := host + strings.TrimSuffix(u.EscapedPath(), "/")
	if u.RawQuery != "" {
		key += "?" + u.RawQuery
	}
	return key, nil
}

// exclusionKeys are the patterns that would exclude an article: its own
// address, and its host and every domain above it.
func exclusionKeys(raw string) []string {
	key, err := articleAddress(raw)
	if err != nil {
		return nil
	}
	u, _ := url.Parse(raw)
	keys := []string{"url:" + key}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	for host != "" {
		keys = append(keys, "host:"+host)
		_, rest, found := strings.Cut(host, ".")
		if !found {
			break
		}
		host = rest
	}
	return keys
}

// runTakedown is the takedown command, given the arguments after its name.
// Removals are made in the removal register, so it only reads.
func runTakedown(ctx context.Context, db *sql.DB, args []string, out io.Writer) error {
	switch {
	case len(args) == 1 && args[0] == "list":
		g, err := loadRegister(ctx, db)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "# The removal register in force (%s).\n", map[string]string{"remote": "from the repository", "database": "made from this database's old exclusions"}[g.origin])
		for _, l := range g.now().lines {
			fmt.Fprintln(out, l)
		}
		return nil
	case len(args) == 1 && args[0] == "export":
		body, err := legacyRegister(ctx, db)
		if err == nil {
			_, err = io.WriteString(out, body)
		}
		return err
	case len(args) > 0 && args[0] == "author":
		return runAuthorAudit(ctx, db, args, out)
	case len(args) > 0 && (args[0] == "add" || args[0] == "remove" || args[0] == "item" || args[0] == "cache"):
		return errors.New("removals are made in the removal register now; see docs/CONTENT-REQUESTS.md")
	}
	return errors.New("usage: yavchn takedown list | export | author audit hn|lobsters <name>")
}

// takedownMain runs the takedown command against the server's database
// and exits.
func takedownMain(args []string) {
	ctx := context.Background()
	path := os.Getenv("YAVCHN_DB_PATH")
	if path == "" {
		path = "./yavchn.db"
	}
	db, err := OpenDB(ctx, path)
	if err == nil {
		err = runTakedown(ctx, db, args, os.Stdout)
		db.Close()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
