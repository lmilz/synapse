package extract

// stripCode returns a copy of src with fenced code blocks and inline code
// spans replaced by spaces. Newline bytes are always preserved so that byte
// offsets — and therefore the line numbers computed by findAllWithLines —
// remain identical to the original content.
//
// Fenced code blocks: CommonMark-style, opening line starts with 3+ ` or ~
// (up to 3 leading spaces allowed). Closed by a matching fence (same char,
// same or greater count) at the start of a line.
//
// Inline code spans: backtick-delimited (`code`), single-line only.
func stripCode(src []byte) []byte {
	dst := make([]byte, len(src))
	copy(dst, src)

	n := len(dst)
	i := 0
	inFence := false
	var fenceChar byte
	fenceMinLen := 0

	for i < n {
		// Find end of current line (stop before '\n', do not consume it).
		lineEnd := i
		for lineEnd < n && dst[lineEnd] != '\n' {
			lineEnd++
		}

		if !inFence {
			fc, fl := fenceInfo(dst[i:lineEnd])
			if fl >= 3 {
				// Opening fence: blank line and enter fence mode.
				inFence = true
				fenceChar = fc
				fenceMinLen = fl
				blankRange(dst, i, lineEnd)
			} else {
				// Normal line: strip inline code spans.
				stripInlineCode(dst, i, lineEnd)
			}
		} else {
			fc, fl := fenceInfo(dst[i:lineEnd])
			if fc == fenceChar && fl >= fenceMinLen {
				// Closing fence.
				inFence = false
			}
			// Blank the line regardless (fence body or closing line).
			blankRange(dst, i, lineEnd)
		}

		i = lineEnd + 1 // skip the '\n' byte (or move past end of input)
	}
	return dst
}

// fenceInfo returns the fence character ('`' or '~') and the run length at
// the start of line, skipping up to 3 leading spaces. Returns (0, 0) if no
// fence prefix is found.
func fenceInfo(line []byte) (byte, int) {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 3 {
		i++
	}
	if i >= len(line) {
		return 0, 0
	}
	c := line[i]
	if c != '`' && c != '~' {
		return 0, 0
	}
	count := 0
	for i < len(line) && line[i] == c {
		count++
		i++
	}
	return c, count
}

// blankRange replaces dst[start:end] with spaces.
func blankRange(dst []byte, start, end int) {
	for k := start; k < end; k++ {
		dst[k] = ' '
	}
}

// stripInlineCode replaces backtick-delimited inline code spans within
// dst[start:end] with spaces. Inline code spans do not span lines, so
// this function only looks within a single line segment.
func stripInlineCode(dst []byte, start, end int) {
	i := start
	for i < end {
		if dst[i] != '`' {
			i++
			continue
		}
		// Count the opening run of backticks.
		j := i
		for j < end && dst[j] == '`' {
			j++
		}
		tickLen := j - i

		// Search for a matching closing run of the same length.
		found := false
		k := j
		for k < end {
			if dst[k] != '`' {
				k++
				continue
			}
			l := k
			for l < end && dst[l] == '`' {
				l++
			}
			runLen := l - k
			if runLen == tickLen {
				blankRange(dst, i, l)
				i = l
				found = true
				break
			}
			// Different run length: keep searching from l.
			k = l
		}
		if !found {
			// No closing run found; skip past opening backticks.
			i = j
		}
	}
}
