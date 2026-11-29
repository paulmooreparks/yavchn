package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// The removal register (DESIGN.md, "Removal register") is the one list of
// everything YAVCHN does not show. It lives in a private repository, which
// every instance fetches through Gitea's API at startup and every five
// minutes; a new version applies at once, without a restart. The version
// last applied is kept in the database, so an instance that starts while
// the repository is unreachable still honours every removal it knew.
//
// Each line is a kind and its value:
//
//	item hn 12345             one story or comment
//	author lobsters someone   everything one account wrote
//	article https://...       the reader's copy of one article
//	host example.com          the reader's copies of a site and its subdomains
//	article-hash <64 hex>     one article, by the hash of its address
//
// YAVCHN removes content and never edits it, so there is no kind that
// rewrites part of a comment.

const registerSchema = `
CREATE TABLE IF NOT EXISTS removal_register (
 id INTEGER PRIMARY KEY CHECK (id = 1),
 body TEXT NOT NULL,
 origin TEXT NOT NULL,
 applied_at INTEGER NOT NULL
);`

// removalSources are the sources whose adapters honour item and author
// removals. A line for any other source is refused, since nothing would
// apply it.
var removalSources = map[string]bool{"hn": true, "lobsters": true}

var (
	hnItemRE       = regexp.MustCompile(`^[1-9][0-9]{0,18}$`)
	lobstersItemRE = regexp.MustCompile(`^[a-z0-9]{1,16}$`)
	articleHashRE  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// removals is one version of the register, parsed. A nil *removals removes
// nothing.
type removals struct {
	items    map[string]map[string]bool // source, then item ID
	authors  map[string]map[string]bool // source, then account name
	patterns map[string]bool            // "url:" and "host:" keys, as exclusionPattern makes them
	hashes   map[string]bool            // articleHash values
	lines    []string                   // every removal, canonical, sorted
}

func emptyRemovals() *removals {
	return &removals{items: map[string]map[string]bool{}, authors: map[string]map[string]bool{},
		patterns: map[string]bool{}, hashes: map[string]bool{}}
}

// parseRegister reads a version of the register. Any line it cannot read
// refuses the whole version, with the line's number, so a mistake can never
// lift a removal by being skipped.
func parseRegister(text string) (*removals, error) {
	r := emptyRemovals()
	seen := map[string]bool{}
	for n, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		canon, err := r.add(strings.Fields(line))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n+1, err)
		}
		if !seen[canon] {
			seen[canon] = true
			r.lines = append(r.lines, canon)
		}
	}
	sort.Strings(r.lines)
	return r, nil
}

// add records one line's removal and returns the line as YAVCHN writes it.
func (r *removals) add(f []string) (string, error) {
	if len(f) == 0 {
		return "", errors.New("empty line")
	}
	switch kind := f[0]; kind {
	case "item", "author":
		if len(f) != 3 {
			return "", fmt.Errorf("%s needs a source and a value", kind)
		}
		source, value := f[1], f[2]
		if !removalSources[source] {
			return "", fmt.Errorf("unknown source %q", source)
		}
		if kind == "author" {
			if !userNameRE.MatchString(value) {
				return "", fmt.Errorf("%q is not an account name", value)
			}
			addTo(r.authors, source, value)
		} else {
			if (source == "hn" && !hnItemRE.MatchString(value)) || (source == "lobsters" && !lobstersItemRE.MatchString(value)) {
				return "", fmt.Errorf("%q is not a %s item ID", value, source)
			}
			addTo(r.items, source, value)
		}
		return kind + " " + source + " " + value, nil
	case "article", "host":
		if len(f) != 2 {
			return "", fmt.Errorf("%s needs one value", kind)
		}
		pattern, err := exclusionPattern(f[1])
		if err != nil {
			return "", err
		}
		if (kind == "article") != strings.HasPrefix(pattern, "url:") {
			return "", fmt.Errorf("%q is not %s", f[1], map[string]string{"article": "an article's address", "host": "a host"}[kind])
		}
		r.patterns[pattern] = true
		return kind + " " + f[1], nil
	case "article-hash":
		if len(f) != 2 || !articleHashRE.MatchString(f[1]) {
			return "", errors.New("article-hash needs a 64-character hash")
		}
		r.hashes[f[1]] = true
		return kind + " " + f[1], nil
	default:
		return "", fmt.Errorf("unknown kind %q", kind)
	}
}

func addTo(m map[string]map[string]bool, source, value string) {
	if m[source] == nil {
		m[source] = map[string]bool{}
	}
	m[source][value] = true
}

func (r *removals) item(source, id string) bool { return r != nil && r.items[source][id] }
func (r *removals) author(source, name string) bool {
	return r != nil && r.authors[source][name]
}

// articleHash is an article's address as an article-hash line gives it: the
// address as exclusions compare it, hashed, so an address with a token in
// it need never be written into the register.
func articleHash(raw string) string {
	key, err := articleAddress(raw)
	if err != nil {
		return ""
	}
	return urlHash("article|" + key)
}

// excludes reports whether the reader must not show the article at raw.
func (r *removals) excludes(raw string) bool {
	if r == nil {
		return false
	}
	for _, k := range exclusionKeys(raw) {
		if r.patterns[k] {
			return true
		}
	}
	h := articleHash(raw)
	return h != "" && r.hashes[h]
}

// missing lists the lines of r that next lacks.
func (r *removals) missing(next *removals) []string {
	have := map[string]bool{}
	for _, l := range next.lines {
		have[l] = true
	}
	var out []string
	for _, l := range r.lines {
		if !have[l] {
			out = append(out, l)
		}
	}
	return out
}

// removalRegister holds the version in force and applies new ones.
type removalRegister struct {
	db     *sql.DB
	cur    atomic.Pointer[removals]
	origin string // "remote", or "database" while only the exclusions recorded before the register exist

	mu       sync.Mutex
	onChange []func(old, next *removals)

	url, token string
	client     *http.Client
}

func (g *removalRegister) now() *removals {
	if g == nil {
		return nil
	}
	return g.cur.Load()
}

// view is a source adapter's window on the register.
func (g *removalRegister) view(source string) *contentExclusions {
	return &contentExclusions{source: source, now: g.now}
}

// whenChanged runs fn after each new version is applied, with the version
// it replaced.
func (g *removalRegister) whenChanged(fn func(old, next *removals)) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.onChange = append(g.onChange, fn)
}

// loadRegister reads the version last applied. A database from before the
// register has none, so its first one is made from the exclusions it
// recorded with the old takedown commands, and kept as "database" until the
// repository's version takes over.
func loadRegister(ctx context.Context, db *sql.DB) (*removalRegister, error) {
	g := &removalRegister{db: db, url: envOr("YAVCHN_REMOVALS_URL", ""), token: envOr("YAVCHN_REMOVALS_TOKEN", ""),
		client: &http.Client{Timeout: 15 * time.Second}}
	var body string
	err := db.QueryRowContext(ctx, `SELECT body, origin FROM removal_register WHERE id = 1`).Scan(&body, &g.origin)
	if errors.Is(err, sql.ErrNoRows) {
		if body, err = legacyRegister(ctx, db); err != nil {
			return nil, err
		}
		g.origin = "database"
		if _, err := db.ExecContext(ctx, `INSERT INTO removal_register(id, body, origin, applied_at) VALUES (1, ?, ?, ?)`,
			body, g.origin, time.Now().Unix()); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	r, err := parseRegister(body)
	if err != nil {
		return nil, fmt.Errorf("stored removal register: %w", err)
	}
	g.cur.Store(r)
	return g, nil
}

// legacyRegister writes the exclusions the old takedown commands recorded
// as register lines, which is also what takedown export prints.
func legacyRegister(ctx context.Context, db *sql.DB) (string, error) {
	var b strings.Builder
	rows, err := db.QueryContext(ctx, `SELECT kind, source, value FROM content_exclusions ORDER BY kind, source, value`)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var kind, source, value string
		if err := rows.Scan(&kind, &source, &value); err != nil {
			rows.Close()
			return "", err
		}
		fmt.Fprintf(&b, "%s %s %s\n", kind, source, value)
	}
	if err := closeRows(rows); err != nil {
		return "", err
	}
	rows, err = db.QueryContext(ctx, `SELECT pattern FROM reader_exclusions ORDER BY pattern`)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var pattern string
		if err := rows.Scan(&pattern); err != nil {
			rows.Close()
			return "", err
		}
		// A stored address has no scheme; exclusions treat http and https
		// alike, so https stands for both.
		if kind, value, _ := strings.Cut(pattern, ":"); kind == "host" {
			fmt.Fprintf(&b, "host %s\n", value)
		} else {
			fmt.Fprintf(&b, "article https://%s\n", value)
		}
	}
	return b.String(), closeRows(rows)
}

// apply puts a new version in force: stores it, swaps it in, and tells the
// adapters and the reader, which drop what it now removes.
func (g *removalRegister) apply(ctx context.Context, body string, r *removals) error {
	if _, err := g.db.ExecContext(ctx, `INSERT INTO removal_register(id, body, origin, applied_at) VALUES (1, ?, 'remote', ?)
		ON CONFLICT(id) DO UPDATE SET body = excluded.body, origin = excluded.origin, applied_at = excluded.applied_at`,
		body, time.Now().Unix()); err != nil {
		return err
	}
	old := g.cur.Swap(r)
	g.origin = "remote"
	g.mu.Lock()
	fns := append([]func(old, next *removals){}, g.onChange...)
	g.mu.Unlock()
	for _, fn := range fns {
		fn(old, r)
	}
	return nil
}

// refresh fetches the repository's version and applies it when it differs
// from the one in force. A version that cannot be read is refused whole.
// While the register in force is still the one made from this database's
// old exclusions, a version that lacks any of them is refused too, so
// moving to the register can never lift a removal by mistake.
func (g *removalRegister) refresh(ctx context.Context) error {
	body, err := g.fetch(ctx)
	if err != nil {
		return err
	}
	r, err := parseRegister(body)
	if err != nil {
		return fmt.Errorf("the removal register was refused: %w", err)
	}
	cur := g.now()
	if g.origin == "database" {
		if lost := cur.missing(r); len(lost) > 0 {
			return fmt.Errorf("the removal register lacks %d removals this database recorded; run takedown export and add them", len(lost))
		}
	}
	if g.origin == "remote" && strings.Join(cur.lines, "\n") == strings.Join(r.lines, "\n") {
		return nil
	}
	if err := g.apply(ctx, body, r); err != nil {
		return err
	}
	slog.Info("removal register applied", "removals", len(r.lines))
	return nil
}

// fetch reads the register file through Gitea's raw-file API, which the
// configured address points at, with the read-only token.
func (g *removalRegister) fetch(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "token "+g.token)
	resp, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("removal register: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return string(data), err
}

// Start fetches the register now and every five minutes. Without an
// address configured, the version last applied stays in force.
func (g *removalRegister) Start(ctx context.Context) {
	if g.url == "" || g.token == "" {
		slog.Warn("no removal register configured; the removals last applied stay in force")
		return
	}
	run := func() {
		c, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if err := g.refresh(c); err != nil {
			slog.Error("removal register", "err", err)
		}
	}
	run()
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				run()
			}
		}
	}()
}

// dropCovered deletes the stored article copies a new version removes.
func dropCovered(ctx context.Context, db *sql.DB, r *removals) (int, error) {
	rows, err := db.QueryContext(ctx, `SELECT url_hash, url FROM articles`)
	if err != nil {
		return 0, err
	}
	var doomed []string
	for rows.Next() {
		var hash, raw string
		if err := rows.Scan(&hash, &raw); err != nil {
			rows.Close()
			return 0, err
		}
		if r.excludes(raw) {
			doomed = append(doomed, hash)
		}
	}
	if err := closeRows(rows); err != nil {
		return 0, err
	}
	for _, hash := range doomed {
		if _, err := db.ExecContext(ctx, `DELETE FROM articles WHERE url_hash = ?`, hash); err != nil {
			return 0, err
		}
	}
	return len(doomed), nil
}

func envOr(name, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		return v
	}
	return fallback
}
