package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// content_exclusions held the contributor removals the old takedown
// commands made. The removal register (register.go) replaced it; it is read
// once, to make a database's first register, and never written.
const contentExclusionSchema = `
CREATE TABLE IF NOT EXISTS content_exclusions (
 source TEXT NOT NULL, kind TEXT NOT NULL, value TEXT NOT NULL,
 added_at INTEGER NOT NULL, PRIMARY KEY(source,kind,value)
);`

var errContentRemoved = errors.New("content unavailable at the contributor's request")
var errSourceDocument = errors.New("source pages must use the source reader")

func checkSourceDocument(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSuffix(u.Hostname(), ".")) {
	case "news.ycombinator.com", "hacker-news.firebaseio.com", "hn.algolia.com", "lobste.rs", "www.lobste.rs",
		"yavchn.com", "www.yavchn.com", "beta.yavchn.com", "yavchn.parkscomputing.com":
		return errSourceDocument
	}
	return nil
}

// contentExclusions is one source adapter's view of the removal register.
// Each check reads the version in force, so a new version applies at once;
// the register also has the adapters drop their cached copies when it
// changes (purge), since threads are filtered as they are fetched.
type contentExclusions struct {
	source string
	now    func() *removals
}

func (p *contentExclusions) set() *removals {
	if p == nil || p.now == nil {
		return nil
	}
	return p.now()
}

// A nil view, as an adapter built without a register has, removes nothing.
func (p *contentExclusions) author(name string) bool {
	return p != nil && p.set().author(p.source, name)
}
func (p *contentExclusions) item(id string) bool           { return p != nil && p.set().item(p.source, id) }
func (p *contentExclusions) blocks(id, author string) bool { return p.item(id) || p.author(author) }

// fixedExclusions is a view of one fixed version, for tests.
func fixedExclusions(source string, r *removals) *contentExclusions {
	return &contentExclusions{source: source, now: func() *removals { return r }}
}

// Copy retained nodes so filtering never mutates a cached thread. Replies by
// other contributors survive in their original order when a parent is omitted.
func (p *contentExclusions) comments(comments []*Comment) []*Comment {
	var out []*Comment
	for _, c := range comments {
		children := p.comments(c.Children)
		if p.blocks(c.ID, c.Author) {
			out = append(out, children...)
			continue
		}
		shown := *c
		shown.Children = children
		out = append(out, &shown)
	}
	return out
}

func contentGone(w http.ResponseWriter) {
	w.Header().Set("X-Robots-Tag", "noindex")
	w.Header().Set("Cache-Control", "no-store")
	http.Error(w, "This content is no longer available.", http.StatusGone)
}

// runAuthorAudit counts the stored article copies and private account
// documents that mention an account name, and lists the copies as
// article-hash lines ready for the register.
func runAuthorAudit(ctx context.Context, db *sql.DB, args []string, out io.Writer) error {
	usage := errors.New("usage: yavchn takedown author audit hn|lobsters <name>")
	if len(args) == 4 && args[0] == "author" && args[1] == "audit" && removalSources[args[2]] && userNameRE.MatchString(args[3]) {
		ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
		var articles, accounts int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM articles WHERE instr(lower(title || ' ' || byline || ' ' || content),lower(?))>0`, args[3]).Scan(&articles); err != nil {
			return err
		}
		// Account tables are optional when only the standalone cache is used.
		var present int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='table' AND name='account_data'`).Scan(&present); err != nil {
			return err
		}
		if present > 0 {
			if err := db.QueryRowContext(ctx, `SELECT count(*) FROM account_data WHERE instr(lower(document),lower(?))>0`, args[3]).Scan(&accounts); err != nil {
				return err
			}
		}
		fmt.Fprintf(out, "Article cache rows mentioning identifier: %d\nPrivate account documents mentioning identifier: %d\nThis text audit does not detect unattributed quotations or offline browser copies.\n", articles, accounts)
		if articles == 0 {
			return nil
		}
		rows, err := db.QueryContext(ctx, `SELECT url FROM articles WHERE instr(lower(title || ' ' || byline || ' ' || content),lower(?))>0`, args[3])
		if err != nil {
			return err
		}
		for rows.Next() {
			var raw string
			if err := rows.Scan(&raw); err != nil {
				rows.Close()
				return err
			}
			u, err := url.Parse(raw)
			if err != nil {
				rows.Close()
				return err
			}
			// The address is shown without its query, which can hold a
			// token; the hash line removes the whole address.
			u.User, u.RawQuery, u.Fragment = nil, "", ""
			fmt.Fprintf(out, "article-hash %s  # %s\n", articleHash(raw), u.String())
		}
		return closeRows(rows)
	}
	return usage
}
