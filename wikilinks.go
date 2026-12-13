// Copyright 2026 Blue Static <https://www.bluestatic.org>
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"strings"
	"sync"

	"go.abhg.dev/goldmark/wikilink"
)

type wikilinkResolver struct {
	blog   *Blog
	mu     sync.RWMutex
	lookup map[string]*Post
}

func NewWikilinkExtender(blog *Blog) *wikilink.Extender {
	r := &wikilinkResolver{blog: blog}
	blog.wikilinkResolver = r
	return &wikilink.Extender{Resolver: r}
}

func (wl *wikilinkResolver) ResolveWikilink(node *wikilink.Node) (destination []byte, err error) {
	if err := wl.buildLookup(); err != nil {
		return nil, err
	}
	if node.Target == nil {
		return nil, nil
	}
	t := string(node.Target)

	wl.mu.RLock()
	defer wl.mu.RUnlock()
	if d, ok := wl.lookup[t]; ok {
		post, ok := node.OwnerDocument().Meta()[PostMetaName].(*Post)
		if !ok {
			return nil, fmt.Errorf("Could not find Post for the current page, use WithPostContext()")
		}
		rel := post.CreateRelativePath()
		return []byte(rel + d.CreateURL()), nil
	}
	return nil, fmt.Errorf("Could not find blog post for file %q", t)
}

func (wl *wikilinkResolver) Reset() {
	if wl == nil {
		return
	}
	wl.mu.Lock()
	wl.lookup = nil
	wl.mu.Unlock()
}

func (wl *wikilinkResolver) buildLookup() error {
	wl.mu.Lock()
	defer wl.mu.Unlock()
	if wl.lookup != nil {
		return nil
	}

	posts, err := GetPostsInDirectory(wl.blog.GetPostsDir())
	if err != nil {
		return err
	}

	wl.lookup = make(map[string]*Post)

	for _, post := range posts {
		name := post.Filename
		hasMD := strings.HasSuffix(name, ".md")

		for {
			wl.lookup[name] = post
			if hasMD {
				wl.lookup[name[:len(name)-3]] = post
			}

			idx := strings.Index(name, "/")
			if idx == -1 {
				break
			}
			name = name[idx+1:]
		}
	}

	return nil
}
