package extract

import (
	"regexp"
	"sort"
)

// matchWithLine holds a regex match together with its 1-based line number and
// capture groups.
type matchWithLine struct {
	line   int      // 1-based
	groups []string // groups[0] = full match, groups[1..] = captures
}

// findAllWithLines runs re.FindAllSubmatchIndex and attaches 1-based line
// numbers to each match. More robust than line-by-line matching for large
// files; also handles multi-line content correctly.
func findAllWithLines(content []byte, re *regexp.Regexp) []matchWithLine {
	idx := re.FindAllSubmatchIndex(content, -1)
	if len(idx) == 0 {
		return nil
	}
	lineStarts := computeLineStarts(content)
	out := make([]matchWithLine, 0, len(idx))
	for _, m := range idx {
		groups := make([]string, len(m)/2)
		for i := range groups {
			start, end := m[2*i], m[2*i+1]
			if start >= 0 && end >= 0 {
				groups[i] = string(content[start:end])
			}
		}
		out = append(out, matchWithLine{
			line:   lineFor(lineStarts, m[0]),
			groups: groups,
		})
	}
	return out
}

// computeLineStarts returns the byte offsets of every line start.
// Offset 0 is always included (start of the first line).
func computeLineStarts(content []byte) []int {
	starts := []int{0}
	for i, b := range content {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// lineFor returns the 1-based line number for a byte offset.
// Uses binary search: O(log n) per lookup.
func lineFor(starts []int, offset int) int {
	// Largest index i such that starts[i] <= offset.
	i := sort.SearchInts(starts, offset+1) - 1
	if i < 0 {
		return 1
	}
	return i + 1
}
