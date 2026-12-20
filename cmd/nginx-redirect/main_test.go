package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderExactHostsAndChain(t *testing.T) {
	entries := []journal{{Status: "completed", Redirects: []redirect{
		{From: "https://ja.example.test/tag/%E6%97%A7/", To: "https://ja.example.test/tag/middle/"},
		{From: "https://en.example.test/tag/old/", To: "https://en.example.test/tag/new/"},
		{From: "https://ja.example.test/tag/middle/", To: "https://ja.example.test/tag/final/"},
	}}}
	var out bytes.Buffer
	if err := render(&out, entries); err != nil {
		t.Fatal(err)
	}
	result := out.String()
	for _, key := range []string{`ja\\.example\\.test:/tag/旧/?$`, `en\\.example\\.test:/tag/old/?$`, `https://ja.example.test/tag/final/`, `$is_args$args`} {
		if !strings.Contains(result, key) {
			t.Fatalf("missing %q:\n%s", key, result)
		}
	}
}

func TestConflictsAndCycles(t *testing.T) {
	for _, redirects := range [][]redirect{
		{{From: "https://en.example.test/tag/a/", To: "https://en.example.test/tag/b/"}, {From: "https://en.example.test/tag/a/", To: "https://en.example.test/tag/c/"}},
		{{From: "https://en.example.test/tag/a/", To: "https://en.example.test/tag/b/"}, {From: "https://en.example.test/tag/b/", To: "https://en.example.test/tag/a/"}},
		{{From: "https://en.example.test/tag/a/?x=y", To: "https://en.example.test/tag/b/"}},
	} {
		var out bytes.Buffer
		if err := render(&out, []journal{{Status: "completed", Redirects: redirects}}); err == nil || out.Len() != 0 {
			t.Fatalf("expected failure without output, got %v: %s", err, out.String())
		}
	}
}
