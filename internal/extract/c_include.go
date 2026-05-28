package extract

import (
	"regexp"
	"codeberg.org/lmilz/synapse/internal/graph"
)

// cIncludeRe matches quoted #include "foo.h" directives only.
// Angle-bracket includes (#include <stdio.h>) are intentionally ignored because
// they reference system headers, not files in the repository.
var cIncludeRe = regexp.MustCompile(`(?m)^\s*#\s*include\s+"([^"]+)"`)

type cIncludeExtractor struct{}

func (cIncludeExtractor) Extract(content []byte) []RawRef {
	var refs []RawRef
	for _, m := range findAllWithLines(content, cIncludeRe) {
		refs = append(refs, RawRef{
			Target:     m.groups[1],
			Type:       graph.EdgeCInclude,
			LineNumber: m.line,
		})
	}
	return refs
}
