package extract

import (
	"testing"

	"codeberg.org/lmilz/synapse/internal/graph"
)

func TestWikiLinkExtractor(t *testing.T) {
	ext := wikilinkExtractor{}

	tests := []struct {
		name    string
		content string
		want    []RawRef
	}{
		{
			name:    "simple wikilink",
			content: "See [[my-note]] for more.",
			want: []RawRef{
				{Target: "my-note", Type: graph.EdgeWikiLink, LineNumber: 1},
			},
		},
		{
			name:    "wikilink with display text",
			content: "See [[my-note|display text]] here.",
			want: []RawRef{
				{Target: "my-note", Type: graph.EdgeWikiLink, LineNumber: 1},
			},
		},
		{
			name:    "wikilink with anchor",
			content: "See [[my-note#section]] here.",
			want: []RawRef{
				{Target: "my-note", Type: graph.EdgeWikiLink, LineNumber: 1},
			},
		},
		{
			name:    "wikilink with anchor and display",
			content: "See [[my-note#section|display text]].",
			want: []RawRef{
				{Target: "my-note", Type: graph.EdgeWikiLink, LineNumber: 1},
			},
		},
		{
			name:    "multiple wikilinks",
			content: "Links: [[note-a]] and [[note-b]] and [[note-c]]",
			want: []RawRef{
				{Target: "note-a", Type: graph.EdgeWikiLink, LineNumber: 1},
				{Target: "note-b", Type: graph.EdgeWikiLink, LineNumber: 1},
				{Target: "note-c", Type: graph.EdgeWikiLink, LineNumber: 1},
			},
		},
		{
			name:    "multiline with correct line numbers",
			content: "First line has [[first]]\nSecond line has [[second|alias]]\nThird has [[third#anchor]]",
			want: []RawRef{
				{Target: "first", Type: graph.EdgeWikiLink, LineNumber: 1},
				{Target: "second", Type: graph.EdgeWikiLink, LineNumber: 2},
				{Target: "third", Type: graph.EdgeWikiLink, LineNumber: 3},
			},
		},
		{
			name:    "no wikilinks",
			content: "Just plain text without any brackets.",
			want:    nil,
		},
		{
			name:    "anchor-only target should be skipped",
			content: "[[#anchor-only]]",
			want:    nil,
		},
		{
			name:    "path-like wikilink",
			content: "See [[path/to/note]] for context.",
			want: []RawRef{
				{Target: "path/to/note", Type: graph.EdgeWikiLink, LineNumber: 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ext.Extract([]byte(tt.content))
			if !rawRefsEqual(got, tt.want) {
				t.Errorf("got  %v\nwant %v", got, tt.want)
			}
		})
	}
}

func TestMarkdownLinkExtractor(t *testing.T) {
	ext := markdownLinkExtractor{}

	tests := []struct {
		name    string
		content string
		want    []RawRef
	}{
		{
			name:    "simple markdown link",
			content: "See [my note](my-note.md) for details.",
			want: []RawRef{
				{Target: "my-note.md", Type: graph.EdgeMDLink, LineNumber: 1},
			},
		},
		{
			name:    "link with title attribute",
			content: `See [my note](my-note.md "A great note") here.`,
			want: []RawRef{
				{Target: "my-note.md", Type: graph.EdgeMDLink, LineNumber: 1},
			},
		},
		{
			name:    "link with anchor",
			content: "See [section](guide.md#getting-started).",
			want: []RawRef{
				{Target: "guide.md", Type: graph.EdgeMDLink, LineNumber: 1},
			},
		},
		{
			name:    "skip external URL",
			content: "See [Google](https://google.com) and [mail](mailto:foo@bar.com).",
			want:    nil,
		},
		{
			name:    "skip anchor-only link",
			content: "Jump to [section](#intro).",
			want:    nil,
		},
		{
			name:    "multiple links, mixed",
			content: "[a](a.md) and [external](https://example.com) and [b](b.md#section) and [local](#top)",
			want: []RawRef{
				{Target: "a.md", Type: graph.EdgeMDLink, LineNumber: 1},
				{Target: "b.md", Type: graph.EdgeMDLink, LineNumber: 1},
			},
		},
		{
			name:    "relative path link",
			content: "See [helper](../lib/utils.md).",
			want: []RawRef{
				{Target: "../lib/utils.md", Type: graph.EdgeMDLink, LineNumber: 1},
			},
		},
		{
			name:    "multiline with correct line numbers",
			content: "[a](a.md)\n[b](b.md)\n[c](c.md)",
			want: []RawRef{
				{Target: "a.md", Type: graph.EdgeMDLink, LineNumber: 1},
				{Target: "b.md", Type: graph.EdgeMDLink, LineNumber: 2},
				{Target: "c.md", Type: graph.EdgeMDLink, LineNumber: 3},
			},
		},
		{
			name:    "no markdown links",
			content: "Just plain text without any links.",
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ext.Extract([]byte(tt.content))
			if !rawRefsEqual(got, tt.want) {
				t.Errorf("got  %v\nwant %v", got, tt.want)
			}
		})
	}
}

func TestCIncludeExtractor(t *testing.T) {
	ext := cIncludeExtractor{}

	tests := []struct {
		name    string
		content string
		want    []RawRef
	}{
		{
			name:    "quoted include",
			content: `#include "foo.h"`,
			want: []RawRef{
				{Target: "foo.h", Type: graph.EdgeCInclude, LineNumber: 1},
			},
		},
		{
			name:    "include with spaces",
			content: `  #  include  "bar/baz.h"`,
			want: []RawRef{
				{Target: "bar/baz.h", Type: graph.EdgeCInclude, LineNumber: 1},
			},
		},
		{
			name:    "skip angle-bracket include",
			content: `#include <stdio.h>`,
			want:    nil,
		},
		{
			name:    "mixed includes (only first is matched, regex uses ^ without (?m))",
			content: "#include \"myheader.h\"\n#include <stdlib.h>\n#include \"other.h\"",
			want: []RawRef{
				{Target: "myheader.h", Type: graph.EdgeCInclude, LineNumber: 1},
				{Target: "other.h", Type: graph.EdgeCInclude, LineNumber: 3},
			},
		},
		{
			name:    "no includes",
			content: "int main() { return 0; }",
			want:    nil,
		},
		{
			name:    "relative path include",
			content: `#include "../include/config.h"`,
			want: []RawRef{
				{Target: "../include/config.h", Type: graph.EdgeCInclude, LineNumber: 1},
			},
		},
		{
			name:    "include after newline at start (\\n consumed by \\s*)",
			content: "\n#include \"missed.h\"",
			want: []RawRef{
				{Target: "missed.h", Type: graph.EdgeCInclude, LineNumber: 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ext.Extract([]byte(tt.content))
			if !rawRefsEqual(got, tt.want) {
				t.Errorf("got  %v\nwant %v", got, tt.want)
			}
		})
	}
}

func TestRustUseExtractor(t *testing.T) {
	ext := rustUseExtractor{}

	tests := []struct {
		name    string
		content string
		want    []RawRef
	}{
		{
			name:    "simple crate use",
			content: "use crate::foo::bar;",
			want: []RawRef{
				{Target: "crate::foo::bar", Type: graph.EdgeRustUse, LineNumber: 1},
			},
		},
		{
			name:    "pub use",
			content: "pub use super::utils;",
			want: []RawRef{
				{Target: "super::utils", Type: graph.EdgeRustUse, LineNumber: 1},
			},
		},
		{
			name:    "self use",
			content: "use self::helpers::*;",
			want: []RawRef{
				{Target: "self::helpers::*", Type: graph.EdgeRustUse, LineNumber: 1},
			},
		},
		{
			name:    "no use statement",
			content: "fn main() {\n    let x = 42;\n}",
			want:    nil,
		},
		{
			name:    "multiple uses on separate lines (only first matched, ^ without (?m))",
			content: "use crate::module_a;\nuse super::module_b;\npub use crate::module_c;",
			want: []RawRef{
				{Target: "crate::module_a", Type: graph.EdgeRustUse, LineNumber: 1},
				{Target: "super::module_b", Type: graph.EdgeRustUse, LineNumber: 2},
				{Target: "crate::module_c", Type: graph.EdgeRustUse, LineNumber: 3},
			},
		},
		{
			name:    "deep path",
			content: "use crate::deep::nested::path::Module;",
			want: []RawRef{
				{Target: "crate::deep::nested::path::Module", Type: graph.EdgeRustUse, LineNumber: 1},
			},
		},
		{
			name:    "use not at start of string",
			content: "// comment\nuse crate::missed;",
			want: []RawRef{
				{Target: "crate::missed", Type: graph.EdgeRustUse, LineNumber: 2},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ext.Extract([]byte(tt.content))
			if !rawRefsEqual(got, tt.want) {
				t.Errorf("got  %v\nwant %v", got, tt.want)
			}
		})
	}
}

func TestRustModExtractor(t *testing.T) {
	ext := rustModExtractor{}

	tests := []struct {
		name    string
		content string
		want    []RawRef
	}{
		{
			name:    "simple mod",
			content: "mod helpers;",
			want: []RawRef{
				{Target: "helpers", Type: graph.EdgeRustMod, LineNumber: 1},
			},
		},
		{
			name:    "pub mod",
			content: "pub mod api;",
			want: []RawRef{
				{Target: "api", Type: graph.EdgeRustMod, LineNumber: 1},
			},
		},
		{
			name:    "skip inline mod",
			content: "mod inline { fn foo() {} }",
			want:    nil,
		},
		{
			name:    "multiple mods (only first matched, ^ without (?m))",
			content: "mod a;\npub mod b;\nmod c;",
			want: []RawRef{
				{Target: "a", Type: graph.EdgeRustMod, LineNumber: 1},
				{Target: "b", Type: graph.EdgeRustMod, LineNumber: 2},
				{Target: "c", Type: graph.EdgeRustMod, LineNumber: 3},
			},
		},
		{
			name:    "no mods",
			content: "fn main() {}",
			want:    nil,
		},
		{
			name:    "mod not at start of string",
			content: "#![allow(warnings)]\nmod missed;",
			want: []RawRef{
				{Target: "missed", Type: graph.EdgeRustMod, LineNumber: 2},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ext.Extract([]byte(tt.content))
			if !rawRefsEqual(got, tt.want) {
				t.Errorf("got  %v\nwant %v", got, tt.want)
			}
		})
	}
}

func TestBazelDepExtractor(t *testing.T) {
	ext := bazelDepExtractor{}

	tests := []struct {
		name    string
		content string
		want    []RawRef
	}{
		{
			name:    "local label with colon",
			content: `deps = [":local_target"]`,
			want: []RawRef{
				{Target: ":local_target", Type: graph.EdgeBazelDep, LineNumber: 1},
			},
		},
		{
			name: "srcs attribute with plain filenames",
			content: `srcs = [
    "main.cc",
    "helper.cc",
]`,
			want: []RawRef{
				{Target: "main.cc", Type: graph.EdgeBazelDep, LineNumber: 2},
				{Target: "helper.cc", Type: graph.EdgeBazelDep, LineNumber: 3},
			},
		},
		{
			name: "multiline deps with local labels",
			content: "deps = [\n    \":lib_a\",\n    \":lib_b\",\n]",
			want: []RawRef{
				{Target: ":lib_a", Type: graph.EdgeBazelDep, LineNumber: 2},
				{Target: ":lib_b", Type: graph.EdgeBazelDep, LineNumber: 3},
			},
		},
		{
			name:    "no deps",
			content: `name = "my_target"`,
			want:    nil,
		},
		{
			name:    "data attribute with local labels",
			content: `data = [":config.yaml"]`,
			want: []RawRef{
				{Target: ":config.yaml", Type: graph.EdgeBazelDep, LineNumber: 1},
			},
		},
		{
			name:    "exports attribute",
			content: `exports = [":header"]`,
			want: []RawRef{
				{Target: ":header", Type: graph.EdgeBazelDep, LineNumber: 1},
			},
		},
		{
			name:    "mixed local and plain string",
			content: `deps = [":local_lib", "plain_dep"]`,
			want: []RawRef{
				{Target: ":local_lib", Type: graph.EdgeBazelDep, LineNumber: 1},
				{Target: "plain_dep", Type: graph.EdgeBazelDep, LineNumber: 1},
			},
		},
		{
			name: "runtime_deps attribute",
			content: `runtime_deps = [
    ":runtime_lib",
]`,
			want: []RawRef{
				{Target: ":runtime_lib", Type: graph.EdgeBazelDep, LineNumber: 2},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ext.Extract([]byte(tt.content))
			if !rawRefsEqual(got, tt.want) {
				t.Errorf("got  %v\nwant %v", got, tt.want)
			}
		})
	}
}

// rawRefsEqual compares two RawRef slices ignoring order.
func rawRefsEqual(a, b []RawRef) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}

	// Build a map for easy comparison
	aMap := make(map[RawRef]int, len(a))
	for _, r := range a {
		aMap[r]++
	}
	for _, r := range b {
		aMap[r]--
		if aMap[r] < 0 {
			return false
		}
	}
	return true
}
