package main

import (
	"regexp"
	"testing"
)

func TestRegisterTerm(t *testing.T) {
	cases := []struct {
		line      string
		addresses bool
		matches   []string
		misses    []string
	}{
		{"item hn 12345", true, []string{"item?id=12345", "hn 12345."}, []string{"9123456", "a12345", "12345_"}},
		{"author lobsters some-one_", true, []string{"by Some-One_ today", "/~some-one_"}, []string{"awesome-one_", "some-one_x"}},
		{"article https://www.example.com/a/post/", true, []string{"see example.com/a/post", "HTTP://EXAMPLE.COM/A/POST?x=1"}, []string{"example.com/a", "example_com/a/post"}},
		{"host www.Example.com", true, []string{"blog.example.com", "EXAMPLE.COM/x"}, []string{"example.org", "examplexcom"}},
		{"article-hash 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", false, []string{"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}, []string{"0123456789abcdef"}},
	}
	for _, c := range cases {
		term, _, err := registerTerm(c.line, c.addresses)
		if err != nil || term == "" {
			t.Errorf("%q: %q, %v", c.line, term, err)
			continue
		}
		re := regexp.MustCompile("(?i)" + term)
		for _, s := range c.matches {
			if !re.MatchString(s) {
				t.Errorf("%q should match %q", c.line, s)
			}
		}
		for _, s := range c.misses {
			if re.MatchString(s) {
				t.Errorf("%q should not match %q", c.line, s)
			}
		}
	}
	for _, line := range []string{"host example.com", "article https://example.com/a"} {
		if term, _, err := registerTerm(line, false); term != "" || err != nil {
			t.Errorf("%q with addresses off: %q, %v", line, term, err)
		}
	}
	for _, line := range []string{"rewrite hn 12345", "item hn", "host"} {
		if _, _, err := registerTerm(line, true); err == nil {
			t.Errorf("%q was accepted", line)
		}
	}
}
