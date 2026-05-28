package extract

import (
	"strings"
)

// TagsOf extracts the tags list from YAML frontmatter at the top of a
// Markdown file. It handles both the inline list form (tags: [a, b, c])
// and the block list form (each tag on its own "  - tag" line).
// Returns nil if no frontmatter is found or the tags field is absent/empty.
func TagsOf(content []byte) []string {
	s := string(content)

	// Frontmatter must start at the very beginning of the file.
	if !strings.HasPrefix(s, "---") {
		return nil
	}

	// Skip the opening "---" line.
	nl := strings.IndexByte(s, '\n')
	if nl < 0 {
		return nil
	}
	body := s[nl+1:]

	// Find the closing "---" marker.
	closeIdx := findClosingFence(body)
	if closeIdx < 0 {
		return nil
	}

	return parseTags(body[:closeIdx])
}

// findClosingFence returns the byte index in s of the start of the first
// line that is exactly "---" (optionally followed by whitespace / CR).
// Returns -1 if not found.
func findClosingFence(s string) int {
	i := 0
	for i < len(s) {
		end := strings.IndexByte(s[i:], '\n')
		var line string
		if end < 0 {
			line = s[i:]
		} else {
			line = s[i : i+end]
		}
		trimmed := strings.TrimRight(line, " \t\r")
		if trimmed == "---" {
			return i
		}
		if end < 0 {
			break
		}
		i += end + 1
	}
	return -1
}

// parseTags scans frontmatter text for the tags field and returns its values.
func parseTags(fm string) []string {
	lines := strings.Split(fm, "\n")

	for i, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if !strings.HasPrefix(line, "tags:") && !strings.HasPrefix(line, "tags :") {
			continue
		}

		value := strings.TrimSpace(line[strings.Index(line, ":")+1:])

		// Inline YAML list: tags: [a, b, c]
		if strings.HasPrefix(value, "[") {
			return parseInlineTagList(value)
		}

		// Single bare value: tags: sometag
		if value != "" {
			t := normTag(value)
			if t != "" {
				return []string{t}
			}
			return nil
		}

		// Block list: lines following the tags: key that begin with "  -" or "- "
		var tags []string
		for j := i + 1; j < len(lines); j++ {
			item := strings.TrimRight(lines[j], "\r")
			stripped := strings.TrimSpace(item)
			if strings.HasPrefix(stripped, "- ") || stripped == "-" {
				t := normTag(strings.TrimPrefix(stripped, "- "))
				if t != "" {
					tags = append(tags, t)
				}
			} else if stripped == "" {
				continue // blank line inside block list
			} else {
				break // non-list line: end of tags block
			}
		}
		return tags
	}

	return nil
}

// parseInlineTagList parses a YAML inline sequence like "[a, b, c]".
func parseInlineTagList(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	parts := strings.Split(s, ",")
	var tags []string
	for _, p := range parts {
		t := normTag(p)
		if t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}

// normTag strips surrounding whitespace and quotes from a tag value.
func normTag(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `"'`)
	return strings.TrimSpace(s)
}
