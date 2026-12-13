// Copyright 2026 Blue Static <https://www.bluestatic.org>
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"testing"

	"github.com/yuin/goldmark/ast"
	"go.abhg.dev/goldmark/wikilink"
)

func TestBuildWikilinks(t *testing.T) {
	b, e := ReadBlog("./tests/blackblog.json")
	if e != nil {
		t.Fatalf("Unexpected error reading blog: %v", e)
	}

	wl := wikilinkResolver{blog: b}
	if e := wl.buildLookup(); e != nil {
		t.Errorf("Failed to build lookup: %v", e)
	}

	post := Post{
		Filename:    "",
		URLFragment: "",
		Date:        "",
	}

	tests := []struct {
		link string
		dest string
		err  bool
	}{
		{"tests/simple_post", "2012/1/simple_post.html", false},
		{"simple_post", "2012/1/simple_post.html", false},
		{"simple_post.md", "2012/1/simple_post.html", false},
		{"deep", "recursive_post.html", false},
		{"tests/recurse/bad.md", "", true},
	}
	for i, tc := range tests {
		n := &wikilink.Node{
			Target: []byte(tc.link),
		}
		doc := ast.NewDocument()
		doc.AddMeta(PostMetaName, &post)
		doc.AppendChild(doc, n)

		d, err := wl.ResolveWikilink(n)
		if (err != nil) != tc.err {
			t.Errorf("Expected error resolving case %d : %q, got dest=%q err=%v", i, tc.link, d, err)
			continue
		}
		if ds := string(d); ds != tc.dest {
			t.Errorf("Unexpected destination for case %d : %q, got %q, wanted %q", i, tc.link, ds, tc.dest)
		}
	}
}
