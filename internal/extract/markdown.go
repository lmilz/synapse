package extract

import (
	"regexp"
	"strings"
	"codeberg.org/lmilz/synapse/internal/graph"
)

// wikilinkRe matches [[target]] or [[target|display]].
// Target is everything up to the first | or ].
var wikilinkRe = regexp.MustCompile(`\[\[([^\]\n|]+)(?:\|[^\]]*)?\]\]`)

// mdLinkRe matches [text](target) standard markdown links.
// Parentheses are allowed in the text part but not in the target to avoid
// greedy back-tracking issues.
var mdLinkRe = regexp.MustCompile(`\[([^\]\n]+)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)

type wikilinkExtractor struct{}

func (wikilinkExtractor) Extract(content []byte) []RawRef {
	var refs []RawRef
	// Strip fenced code blocks and inline code spans so that C++ attributes
	// like [[nodiscard]] in code examples are not treated as wiki-links.
	stripped := stripCode(content)
	for _, m := range findAllWithLines(stripped, wikilinkRe) {
		target := strings.TrimSpace(m.groups[1])
		if target == "" {
			continue
		}
		// Strip header anchor suffix ([[note#section]] -> [[note]]).
		if i := strings.IndexByte(target, '#'); i >= 0 {
			target = target[:i]
		}
		if target == "" {
			continue
		}
		refs = append(refs, RawRef{
			Target:     target,
			Type:       graph.EdgeWikiLink,
			LineNumber: m.line,
		})
	}
	return refs
}

type markdownLinkExtractor struct{}

func (markdownLinkExtractor) Extract(content []byte) []RawRef {
	var refs []RawRef
	for _, m := range findAllWithLines(content, mdLinkRe) {
		target := strings.TrimSpace(m.groups[2])
		if target == "" {
			continue
		}
		// Skip external URLs and in-page anchors.
		if isExternalURL(target) || strings.HasPrefix(target, "#") {
			continue
		}
		// Strip anchor suffix (foo.md#section -> foo.md).
		if i := strings.IndexByte(target, '#'); i >= 0 {
			target = target[:i]
		}
		if target == "" {
			continue
		}
		refs = append(refs, RawRef{
			Target:     target,
			Type:       graph.EdgeMDLink,
			LineNumber: m.line,
		})
	}
	return refs
}

func isExternalURL(s string) bool {
	return strings.HasPrefix(s, "http://") ||
		strings.HasPrefix(s, "https://") ||
		strings.HasPrefix(s, "mailto:") ||
		strings.HasPrefix(s, "ftp://")
}
