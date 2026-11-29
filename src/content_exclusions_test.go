package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// testRemovals is a version of the register for the adapter tests.
func testRemovals(t *testing.T, text string) *removals {
	t.Helper()
	r, err := parseRegister(text)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// The audit names no address with its query, which can hold a token, and
// gives each copy as an article-hash line that removes it once applied.
func TestContentCacheAuditAndRemoval(t *testing.T) {
	e := takedownDB(t)
	ctx := context.Background()
	raw := "https://example.com/post?token=secret"
	cacheArticle(t, e, raw)
	if _, err := e.db.Exec(`UPDATE articles SET content='<p>excluded-user</p>'`); err != nil {
		t.Fatal(err)
	}
	var audit bytes.Buffer
	if err := runTakedown(ctx, e.db, []string{"author", "audit", "lobsters", "excluded-user"}, &audit); err != nil {
		t.Fatal(err)
	}
	line := "article-hash " + articleHash(raw)
	if !strings.Contains(audit.String(), "Article cache rows mentioning identifier: 1") || !strings.Contains(audit.String(), line) || strings.Contains(audit.String(), "secret") {
		t.Fatalf("audit disclosure: %s", audit.String())
	}
	useRegister(t, e, line+"\n")
	var count int
	if err := e.db.QueryRow(`SELECT count(*) FROM articles`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("cache retained: %d %v", count, err)
	}
	if _, err := e.Get(ctx, raw, "test"); !errors.Is(err, errExcluded) {
		t.Fatalf("reimport allowed: %v", err)
	}
}

func TestHNContentExclusionsAcrossAdapters(t *testing.T) {
	h := NewHN()
	h.exclusions = fixedExclusions("hn", testRemovals(t, "author hn excluded-user\nitem hn 42\nitem lobsters 43\n"))
	rt := &countingRoundTripper{fn: func(r *http.Request) (*http.Response, error) {
		switch {
		case strings.Contains(r.URL.Path, "/item/"):
			return jsonResp(200, `{"id":43,"by":"excluded-user","text":"private words","type":"comment"}`), nil
		case strings.Contains(r.URL.Path, "/items/"):
			return jsonResp(200, `{"id":1,"author":"someone","children":[{"id":2,"author":"excluded-user","text":"private words","children":[{"id":3,"author":"someone","text":"retained reply"}]},{"id":4,"author":"someone","text":"retained sibling"}]}`), nil
		default:
			return jsonResp(200, `{"hits":[{"objectID":"2","author":"excluded-user","title":"private words","url":"https://example.com/"},{"objectID":"4","author":"someone","title":"retained","url":"https://example.com/"}],"nbPages":1}`), nil
		}
	}}
	h.http = &http.Client{Transport: rt}
	ctx := context.Background()
	for _, check := range []func() error{
		func() error { _, e := h.Item(ctx, "42"); return e },
		func() error { _, e := h.User(ctx, "excluded-user"); return e },
		func() error { _, e := h.AuthorStories(ctx, "excluded-user"); return e },
		func() error { _, e := h.StoryThread(ctx, "42", "test"); return e },
	} {
		if err := check(); !errors.Is(err, errContentRemoved) {
			t.Fatalf("gate: %v", err)
		}
	}
	if rt.Calls() != 0 {
		t.Fatal("known exclusions fetched upstream")
	}
	if _, err := h.Item(ctx, "43"); !errors.Is(err, errContentRemoved) {
		t.Fatalf("newly discovered author: %v", err)
	}
	if _, ok := h.items.Get("43"); ok {
		t.Fatal("excluded item entered cache")
	}
	for i := 0; i < 2; i++ {
		thread, err := h.StoryThread(ctx, "1", "test")
		if err != nil || len(thread.Comments) != 2 || thread.Comments[0].ID != "3" || thread.Comments[1].ID != "4" {
			t.Fatalf("filtered thread: %#v, %v", thread, err)
		}
	}
	hits, _, err := h.Search(ctx, "query", 1)
	if err != nil || len(hits) != 1 || hits[0].ID != "4" {
		t.Fatalf("search: %v, %v", hits, err)
	}
	subs, err := h.FindByURL(ctx, "https://example.com/")
	if err != nil || len(subs) != 1 || subs[0].ID != "4" {
		t.Fatalf("finder: %v, %v", subs, err)
	}
}

func TestContentExclusionHTTPAndExtraction(t *testing.T) {
	s, _ := testServer(t)
	r := testRemovals(t, "author hn excluded-user\nitem hn 42\nauthor lobsters gone-user\nitem lobsters abc123\n")
	h := NewHN()
	h.exclusions = fixedExclusions("hn", r)
	lob := NewLobsters()
	lob.exclusions = fixedExclusions("lobsters", r)
	lob.http = &http.Client{Transport: &countingRoundTripper{fn: func(*http.Request) (*http.Response, error) {
		return nil, errors.New("a removal was fetched upstream")
	}}}
	s.hn, s.sources["hn"], s.sources["lobsters"] = h, h, lob
	mux := http.NewServeMux()
	mux.HandleFunc("GET /story/{source}/{id}", s.StoryPage)
	mux.HandleFunc("GET /window/{key}", s.Window)
	mux.HandleFunc("GET /user/{source}/{name}", s.UserPage)
	mux.HandleFunc("GET /api/discussion", s.DiscussionAPI)
	mux.HandleFunc("GET /api/replies", s.RepliesAPI)
	for _, path := range []string{"/story/hn/42", "/window/hn-42", "/window/reader-1?r.reader-1=hn-42", "/user/hn/excluded-user", "/api/discussion?id=42", "/api/replies?u=excluded-user",
		"/story/lobsters/abc123", "/window/lobsters-abc123", "/user/lobsters/gone-user", "/api/discussion?id=abc123&source=lobsters"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 410 || w.Header().Get("X-Robots-Tag") != "noindex" || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "excluded-user") {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	e := takedownDB(t)
	for _, raw := range []string{"https://news.ycombinator.com/item?id=42", "https://news.ycombinator.com/user?id=someone", "https://hn.algolia.com/api/v1/items/42", "https://hacker-news.firebaseio.com/v0/item/42.json",
		"https://lobste.rs/s/abc123/a_story", "https://lobste.rs/~someone"} {
		cacheArticle(t, e, raw)
		if _, err := e.Get(context.Background(), raw, "test"); !errors.Is(err, errSourceDocument) {
			t.Fatalf("cached source %s: %v", raw, err)
		}
		if _, err := e.ForceGet(context.Background(), raw, "test"); !errors.Is(err, errSourceDocument) {
			t.Fatalf("forced source %s: %v", raw, err)
		}
	}
	if err := e.client.CheckRedirect(httptest.NewRequest("GET", "https://news.ycombinator.com/item?id=42", nil), nil); !errors.Is(err, errSourceDocument) {
		t.Fatal("source redirect bypass")
	}
	useRegister(t, e, "host example.com\n")
	if err := e.client.CheckRedirect(httptest.NewRequest("GET", "https://example.com/post", nil), nil); !errors.Is(err, errExcluded) {
		t.Fatal("publisher redirect bypass")
	}
}

// Lobsters honours the register as Hacker News does: a removed story or
// account is refused before anything is fetched, a story found by a list
// or the finder is left out when its submitter is removed, and a removed
// comment leaves its thread while other people's replies to it stay.
func TestLobstersContentExclusions(t *testing.T) {
	l := NewLobsters()
	l.exclusions = fixedExclusions("lobsters", testRemovals(t, "author lobsters gone-user\nitem lobsters abc123\nitem lobsters c2\nitem hn 777\n"))
	story := func(id, by string) string {
		return `{"short_id":"` + id + `","title":"T ` + id + `","url":"https://example.com/","submitter_user":"` + by + `","comment_count":2}`
	}
	rt := &countingRoundTripper{fn: func(r *http.Request) (*http.Response, error) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/s/xyz789"):
			return jsonResp(200, `{"short_id":"xyz789","submitter_user":"someone","comments":[`+
				`{"short_id":"c1","commenting_user":"someone","comment":"kept"},`+
				`{"short_id":"c2","commenting_user":"someone","comment":"removed item"},`+
				`{"short_id":"c3","parent_comment":"c2","commenting_user":"someone","comment":"reply kept"},`+
				`{"short_id":"c4","commenting_user":"gone-user","comment":"removed author"}]}`), nil
		case strings.HasPrefix(r.URL.Path, "/s/sub999"):
			return jsonResp(200, story("sub999", "gone-user")), nil
		case strings.HasPrefix(r.URL.Path, "/domains/"):
			return jsonResp(200, `[`+story("abc123", "someone")+`,`+story("sub999", "gone-user")+`,`+story("777", "someone")+`]`), nil
		default:
			return jsonResp(200, `[`+story("abc123", "someone")+`,`+story("sub999", "gone-user")+`,`+story("777", "someone")+`]`), nil
		}
	}}
	l.http = &http.Client{Transport: rt}
	ctx := context.Background()
	for _, check := range []func() error{
		func() error { _, e := l.Item(ctx, "abc123"); return e },
		func() error { _, e := l.StoryThread(ctx, "abc123", "test"); return e },
		func() error { _, e := l.User(ctx, "gone-user"); return e },
	} {
		if err := check(); !errors.Is(err, errContentRemoved) {
			t.Fatalf("gate: %v", err)
		}
	}
	if rt.Calls() != 0 {
		t.Fatal("known removals fetched upstream")
	}
	if _, err := l.Item(ctx, "sub999"); !errors.Is(err, errContentRemoved) {
		t.Fatalf("a removed submitter's story: %v", err)
	}
	if _, ok := l.items.Get("sub999"); ok {
		t.Fatal("a removed story entered the cache")
	}
	thread, err := l.StoryThread(ctx, "xyz789", "test")
	if err != nil || len(thread.Comments) != 2 || thread.Comments[0].ID != "c1" || thread.Comments[1].ID != "c3" {
		t.Fatalf("filtered thread: %#v, %v", thread, err)
	}
	ids, _, err := l.StoryIDs(ctx, lobstersTabHottest, 1, true)
	if err != nil || strings.Join(ids, ",") != "777" {
		t.Fatalf("list: %v, %v", ids, err)
	}
	subs, err := l.FindByURL(ctx, "https://example.com/")
	if err != nil || len(subs) != 1 || subs[0].ID != "777" {
		t.Fatalf("finder: %v, %v", subs, err)
	}
}

// A new version of the register applies without a restart: the adapters
// drop what they cached, so a thread fetched before the change is fetched
// again and filtered by the new version.
func TestRegisterAppliesWithoutARestart(t *testing.T) {
	e := takedownDB(t)
	g, err := loadRegister(context.Background(), e.db)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHN()
	h.exclusions = g.view("hn")
	g.whenChanged(func(_, _ *removals) { h.purge() })
	h.http = &http.Client{Transport: &countingRoundTripper{fn: func(*http.Request) (*http.Response, error) {
		return jsonResp(200, `{"id":1,"author":"someone","children":[{"id":2,"author":"someone","text":"words"}]}`), nil
	}}}
	ctx := context.Background()
	if thread, err := h.StoryThread(ctx, "1", "test"); err != nil || len(thread.Comments) != 1 {
		t.Fatalf("before: %v, %v", thread, err)
	}
	applyText(t, g, "item hn 2\n")
	if thread, err := h.StoryThread(ctx, "1", "test"); err != nil || len(thread.Comments) != 0 {
		t.Fatalf("after: %v, %v", thread, err)
	}
	applyText(t, g, "item hn 1\n")
	if _, err := h.StoryThread(ctx, "1", "test"); !errors.Is(err, errContentRemoved) {
		t.Fatalf("a removed story: %v", err)
	}
}
