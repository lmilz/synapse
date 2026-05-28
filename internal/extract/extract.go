// Package extract pulls references out of source files.
//
// Each Extractor implements a simple interface and consumes file content (as
// bytes) to return the raw references it finds. RawRefs are not yet resolved
// to concrete file paths; that happens centrally in the crawler, which has the
// full project context.
package extract

import (
	"codeberg.org/lmilz/synapse/internal/graph"
)

// RawRef is an unresolved reference as found by an extractor in a source file.
// Target is the literal text from the source (e.g. "../foo.h", "crate::bar::baz",
// or "[[some-note]]"). Resolution to an actual file path is done by the crawler.
type RawRef struct {
	Target     string
	Type       graph.EdgeType
	LineNumber int
}

// Extractor returns all RawRefs found in content.
// content is typically the complete file content as bytes.
type Extractor interface {
	Extract(content []byte) []RawRef
}

// ByExtension maps a file extension (lowercase, without leading dot) to the
// extractors that should run on files with that extension.
// A file may have multiple extractors, e.g. ".md" runs both link and wikilink.
var ByExtension = map[string][]Extractor{
	"md":       {markdownLinkExtractor{}, wikilinkExtractor{}},
	"markdown": {markdownLinkExtractor{}, wikilinkExtractor{}},
	"c":        {cIncludeExtractor{}},
	"h":        {cIncludeExtractor{}},
	"cpp":      {cIncludeExtractor{}},
	"hpp":      {cIncludeExtractor{}},
	"cc":       {cIncludeExtractor{}},
	"hh":       {cIncludeExtractor{}},
	"cxx":      {cIncludeExtractor{}},
	"rs":       {rustUseExtractor{}, rustModExtractor{}},
	"bazel":    {bazelDepExtractor{}},
	"bzl":      {bazelDepExtractor{}},
}

// ByName maps exact filenames to extractors for files whose extension alone is
// not sufficient to identify them. BUILD files have no extension; WORKSPACE is
// another common extension-less Bazel file. These are handled here instead of
// ByExtension to avoid false-positive matches on arbitrary extension-less files.
var ByName = map[string][]Extractor{
	"BUILD":     {bazelDepExtractor{}},
	"WORKSPACE": {bazelDepExtractor{}},
}
