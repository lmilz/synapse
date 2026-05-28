package extract

import (
	"regexp"
	"strings"
	"codeberg.org/lmilz/synapse/internal/graph"
)

// bazelListAttrRe matches list attributes like deps=[...], data=[...], srcs=[...]
var bazelListAttrRe = regexp.MustCompile(`(?s)(deps|data|srcs|exports|runtime_deps)\s*=\s*\[(.*?)\]`)

// bazelLabelRe matches Bazel labels and plain filenames inside list attributes.
// Handles:
//
//	//pkg:target   absolute labels (colon in content is now allowed)
//	:local         same-package targets
//	@repo//pkg:t   external repo labels
//	plain.cc       plain filenames (first char not '/' to avoid false positives)
var bazelLabelRe = regexp.MustCompile(`"((?://|@[^/]+//|:)[^"]+|[^"/][^"]*)"`)

type bazelDepExtractor struct{}

func (bazelDepExtractor) Extract(content []byte) []RawRef {
	var refs []RawRef
	src := string(content)

	// Pre-compute line starts for accurate line numbers.
	lineStarts := computeLineStarts(content)

	for _, attr := range bazelListAttrRe.FindAllStringSubmatchIndex(src, -1) {
		listBody := src[attr[4]:attr[5]]
		baseOffset := attr[4]

		for _, lbl := range bazelLabelRe.FindAllStringSubmatchIndex(listBody, -1) {
			label := strings.TrimSpace(listBody[lbl[2]:lbl[3]])
			if label == "" {
				continue
			}

			// External deps (@repo//...) are tracked but left unresolved by the
			// crawler since they live outside the repository.
			absPos := baseOffset + lbl[0]
			refs = append(refs, RawRef{
				Target:     label,
				Type:       graph.EdgeBazelDep,
				LineNumber: lineFor(lineStarts, absPos),
			})
		}
	}
	return refs
}
