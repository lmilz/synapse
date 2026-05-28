package extract

import (
	"regexp"
	"strings"
	"codeberg.org/lmilz/synapse/internal/graph"
)

// rustUseRe matches use crate::foo::bar, use super::baz, use self::qux.
// Brace-grouped imports ({a, b}) are captured as one raw string; the crawler
// resolves path segments individually.
var rustUseRe = regexp.MustCompile(`(?m)^\s*(?:pub\s+)?use\s+((?:crate|super|self)(?:::[^;]+)?)\s*;`)

// rustModRe matches mod foo; and pub mod foo; but not inline mod foo { ... }.
var rustModRe = regexp.MustCompile(`(?m)^\s*(?:pub\s+)?mod\s+([A-Za-z_][A-Za-z0-9_]*)\s*;`)

type rustUseExtractor struct{}

func (rustUseExtractor) Extract(content []byte) []RawRef {
	var refs []RawRef
	for _, m := range findAllWithLines(content, rustUseRe) {
		// Keep the raw :: path; the crawler decides how to map it to a file.
		path := strings.TrimSpace(m.groups[1])
		refs = append(refs, RawRef{
			Target: path,
			Type: graph.EdgeRustUse,
			LineNumber: m.line,
		})
	}
	return refs
}

type rustModExtractor struct{}

func (rustModExtractor) Extract(content []byte) []RawRef {
	var refs []RawRef
	for _, m := range findAllWithLines(content, rustModRe) {
		refs = append(refs, RawRef{
			Target: m.groups[1],
			Type: graph.EdgeRustMod,
			LineNumber: m.line,
		})
	}

	return refs
}
