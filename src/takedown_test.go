package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func takedownDB(t *testing.T) *Extractor {
	t.Helper()
	db, err := OpenDB(context.Background(), filepath.Join(t.TempDir(), "takedown.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return NewExtractor(db)
}

func cacheArticle(t *testing.T, e *Extractor, raw string) {
	t.Helper()
	if _, err := e.db.Exec(`INSERT INTO articles(url_hash,url,fetched_at,title,byline,content)VALUES(?,?,?,'T','','<p>Text</p>')`, articleKey(raw), raw, time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
}

// useRegister gives the extractor a register whose version in force is
// text, applied as a fetched version is, so the copies it covers go.
func useRegister(t *testing.T, e *Extractor, text string) *removalRegister {
	t.Helper()
	ctx := context.Background()
	g, err := loadRegister(ctx, e.db)
	if err != nil {
		t.Fatal(err)
	}
	g.whenChanged(func(_, next *removals) {
		if _, err := dropCovered(ctx, e.db, next); err != nil {
			t.Error(err)
		}
	})
	applyText(t, g, text)
	e.removals = g
	return g
}

func applyText(t *testing.T, g *removalRegister, text string) {
	t.Helper()
	r, err := parseRegister(text)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.apply(context.Background(), text, r); err != nil {
		t.Fatal(err)
	}
}

func TestExclusionPatterns(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.Example.com/post/#comments": "url:example.com/post",
		"http://example.com/post?id=7":           "url:example.com/post?id=7",
		"www.Example.com":                        "host:example.com",
		"blog.example.com.":                      "host:blog.example.com",
	} {
		if got, err := exclusionPattern(in); err != nil || got != want {
			t.Errorf("%q: %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "ftp://example.com/x", "example.com/post", "user@example.com", "https://"} {
		if _, err := exclusionPattern(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// One article's line covers its address however it is written, and a
// site's covers its subdomains, but neither reaches past what it says. An
// article-hash line covers its one article, from its hash alone.
func TestRegisterCoversWhatItSays(t *testing.T) {
	r, err := parseRegister("article https://example.com/post\nhost news.example.org\narticle-hash " + articleHash("https://example.net/secret?token=x") + "\n")
	if err != nil {
		t.Fatal(err)
	}
	for raw, want := range map[string]bool{
		"https://example.com/post":              true,
		"http://www.example.com/post/#top":      true,
		"https://example.com/post?page=2":       false,
		"https://example.com/other":             false,
		"https://news.example.org/a":            true,
		"https://eu.news.example.org/b":         true,
		"https://example.org/c":                 false,
		"https://othernews.example.org/d":       false,
		"http://www.example.net/secret?token=x": true,
		"https://example.net/secret":            false,
	} {
		if got := r.excludes(raw); got != want {
			t.Errorf("%s: excluded %v; want %v", raw, got, want)
		}
	}
}

// A version with any line YAVCHN cannot read is refused whole, with the
// line's number, so a mistake can never lift a removal by being skipped.
func TestRegisterRefusesWhatItCannotRead(t *testing.T) {
	for _, bad := range []string{
		"remove hn 1", "item hn", "item hn 042", "item hn -1", "item reddit 1", "item lobsters ABC",
		"author hn bad/name", "article example.com", "host https://example.com/post", "article-hash abc",
		"item hn 1 2",
	} {
		if _, err := parseRegister("# fine\nitem hn 1\n" + bad + "\n"); err == nil || !strings.Contains(err.Error(), "line 3") {
			t.Errorf("%q: %v", bad, err)
		}
	}
	r, err := parseRegister("\n# a comment\nitem hn 7\n  author   lobsters someone  \nitem hn 7\nitem lobsters abc123\n")
	if err != nil || strings.Join(r.lines, "|") != "author lobsters someone|item hn 7|item lobsters abc123" {
		t.Fatalf("%v, %v", r, err)
	}
	if !r.item("hn", "7") || r.item("lobsters", "7") || !r.author("lobsters", "someone") || r.author("hn", "someone") {
		t.Fatal("removals reached the wrong source")
	}
}

// A new version deletes the stored copies it covers at once, and the reader
// refuses the article without fetching it, even when asked to refresh.
// Taking the line out shows the article again.
func TestRegisterStopsTheReader(t *testing.T) {
	e := takedownDB(t)
	ctx := context.Background()
	cacheArticle(t, e, "https://blog.example.com/one")
	cacheArticle(t, e, "https://www.blog.example.com/two")
	cacheArticle(t, e, "https://example.net/three")
	g := useRegister(t, e, "host blog.example.com\n")
	var left int
	if err := e.db.QueryRow(`SELECT count(*) FROM articles`).Scan(&left); err != nil || left != 1 {
		t.Fatalf("%d cached articles left, %v", left, err)
	}
	if _, err := e.Get(ctx, "https://blog.example.com/one", "203.0.113.1"); !errors.Is(err, errExcluded) {
		t.Errorf("Get: %v", err)
	}
	if _, err := e.ForceGet(ctx, "https://blog.example.com/new", "203.0.113.1"); !errors.Is(err, errExcluded) {
		t.Errorf("ForceGet: %v", err)
	}
	if a, err := e.Get(ctx, "https://example.net/three", "203.0.113.1"); err != nil || a.Title != "T" {
		t.Errorf("an article outside the removal: %v", err)
	}
	if err := e.client.CheckRedirect(httptest.NewRequest("GET", "https://blog.example.com/x", nil), nil); !errors.Is(err, errExcluded) {
		t.Error("a redirect reached a removed site")
	}

	s := &Server{extract: e}
	rec := httptest.NewRecorder()
	s.ArticleAPI(rec, httptest.NewRequest("GET", "/api/article?url=https://blog.example.com/one", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "not available in YAVCHN's reader") || strings.Contains(rec.Body.String(), "archive.org") || strings.Contains(rec.Body.String(), "publisher asked") || rec.Header().Get("X-Robots-Tag") != "noindex" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("reader got %d: %s", rec.Code, rec.Body)
	}

	var out bytes.Buffer
	if err := runTakedown(ctx, e.db, []string{"list"}, &out); err != nil || !strings.Contains(out.String(), "host blog.example.com\n") || !strings.Contains(out.String(), "from the repository") {
		t.Errorf("list: %q, %v", out.String(), err)
	}
	applyText(t, g, "# nothing removed\n")
	if e.removals.now().excludes("https://blog.example.com/one") {
		t.Error("taking the line out left it in force")
	}
	for _, args := range [][]string{{"add", "example.com"}, {"remove", "example.com"}, {"item", "add", "hn", "1"}, {"cache", "exclude", "x"}} {
		if err := runTakedown(ctx, e.db, args, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "removal register") {
			t.Errorf("%v: %v", args, err)
		}
	}
}

// A database from before the register starts with one made from the
// exclusions it recorded, which export prints, and the repository's version
// cannot take over until it holds every one of them.
func TestRegisterTakesOverFromTheDatabase(t *testing.T) {
	e := takedownDB(t)
	ctx := context.Background()
	for _, q := range []string{
		`INSERT INTO content_exclusions(source,kind,value,added_at) VALUES('hn','item','42',1),('hn','author','someone',1)`,
		`INSERT INTO reader_exclusions(pattern,added_at) VALUES('host:example.com',1),('url:example.org/post?id=7',1)`,
	} {
		if _, err := e.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	var export bytes.Buffer
	if err := runTakedown(ctx, e.db, []string{"export"}, &export); err != nil {
		t.Fatal(err)
	}
	want := "author hn someone\nitem hn 42\nhost example.com\narticle https://example.org/post?id=7\n"
	if export.String() != want {
		t.Fatalf("export: %q", export.String())
	}
	g, err := loadRegister(ctx, e.db)
	if err != nil || g.origin != "database" || !g.now().item("hn", "42") || !g.now().excludes("http://www.example.org/post?id=7") {
		t.Fatalf("first register: %v, %v", g, err)
	}

	body := "item hn 42\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token read-only" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		w.Write([]byte(body))
	}))
	defer srv.Close()
	g.url, g.token = srv.URL, "read-only"
	changes := 0
	g.whenChanged(func(_, _ *removals) { changes++ })
	if err := g.refresh(ctx); err == nil || !strings.Contains(err.Error(), "lacks 3 removals") || !g.now().author("hn", "someone") {
		t.Fatalf("an incomplete first version took over: %v", err)
	}
	body = want + "item lobsters abc123\n"
	if err := g.refresh(ctx); err != nil || g.origin != "remote" || !g.now().item("lobsters", "abc123") || changes != 1 {
		t.Fatalf("the complete version: %v, %d changes", err, changes)
	}
	// Once the repository's version is in force it may lift a removal, and
	// an unreadable version is refused whole.
	body = "item hn 42\n"
	if err := g.refresh(ctx); err != nil || g.now().author("hn", "someone") {
		t.Fatalf("a lifted removal: %v", err)
	}
	body = "item hn 42\nitem hn nope\n"
	if err := g.refresh(ctx); err == nil || !g.now().item("hn", "42") {
		t.Fatalf("an unreadable version: %v", err)
	}
	if err := g.refresh(ctx); err == nil || changes != 2 {
		t.Fatalf("changes: %d", changes)
	}
	// A restart keeps the version last applied, whatever the repository says.
	again, err := loadRegister(ctx, e.db)
	if err != nil || again.origin != "remote" || strings.Join(again.now().lines, "|") != "item hn 42" {
		t.Fatalf("restart: %v, %v", again.now(), err)
	}
	g.token = "wrong"
	if err := g.refresh(ctx); err == nil || !g.now().item("hn", "42") {
		t.Fatalf("a refused fetch: %v", err)
	}
}
