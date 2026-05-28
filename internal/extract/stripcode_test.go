package extract

import (
	"testing"
)

func TestStripCode_FencedBlock(t *testing.T) {
	ext := wikilinkExtractor{}

	// [[nodiscard]] inside a fenced code block must not produce a wiki-link.
	content := "Intro text with [[real-link]].\n```cpp\n[[nodiscard]] int foo();\n[[likely]] branch;\n```\nAfter block [[another]]."
	refs := ext.Extract([]byte(content))

	targets := map[string]bool{}
	for _, r := range refs {
		targets[r.Target] = true
	}

	if targets["nodiscard"] {
		t.Error("[[nodiscard]] inside fenced block should not be extracted")
	}
	if targets["likely"] {
		t.Error("[[likely]] inside fenced block should not be extracted")
	}
	if !targets["real-link"] {
		t.Error("[[real-link]] before fence should be extracted")
	}
	if !targets["another"] {
		t.Error("[[another]] after fence should be extracted")
	}
}

func TestStripCode_TildeFence(t *testing.T) {
	ext := wikilinkExtractor{}
	content := "Before [[ok]].\n~~~\n[[in-tilde]]\n~~~\nAfter."
	refs := ext.Extract([]byte(content))

	targets := map[string]bool{}
	for _, r := range refs {
		targets[r.Target] = true
	}

	if targets["in-tilde"] {
		t.Error("[[in-tilde]] inside tilde fence should not be extracted")
	}
	if !targets["ok"] {
		t.Error("[[ok]] before tilde fence should be extracted")
	}
}

func TestStripCode_InlineCode(t *testing.T) {
	ext := wikilinkExtractor{}

	// [[nodiscard]] in inline code must not be extracted.
	content := "Use the `[[nodiscard]]` attribute. But see [[real]] here."
	refs := ext.Extract([]byte(content))

	targets := map[string]bool{}
	for _, r := range refs {
		targets[r.Target] = true
	}

	if targets["nodiscard"] {
		t.Error("[[nodiscard]] inside inline code should not be extracted")
	}
	if !targets["real"] {
		t.Error("[[real]] outside inline code should be extracted")
	}
}

func TestStripCode_LineNumbersPreserved(t *testing.T) {
	ext := wikilinkExtractor{}
	// Lines 1 and 3 are fence lines (blanked), link on line 5 must keep correct number.
	content := "```\nfenced line\n```\nnormal line\n[[target]]"
	refs := ext.Extract([]byte(content))

	if len(refs) != 1 {
		t.Fatalf("expected 1 ref, got %d: %v", len(refs), refs)
	}
	if refs[0].Target != "target" {
		t.Errorf("expected target 'target', got %q", refs[0].Target)
	}
	if refs[0].LineNumber != 5 {
		t.Errorf("expected line 5, got %d", refs[0].LineNumber)
	}
}

func TestStripCodeRaw(t *testing.T) {
	tests := []struct {
		name  string
		input string
		// Which strings should be blanked (replaced by spaces)?
		blanked []string
		// Which strings should be preserved?
		kept []string
	}{
		{
			name:    "backtick inline",
			input:   "text `code` text",
			blanked: []string{"`code`"},
			kept:    []string{"text"},
		},
		{
			name:    "double backtick inline",
			input:   "text ``co`de`` text",
			blanked: []string{"``co`de``"},
			kept:    []string{"text"},
		},
		{
			name:    "fenced block preserves newlines",
			input:   "a\n```\nb\n```\nc",
			blanked: []string{"```", "b"},
			kept:    []string{"a", "c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := string(stripCode([]byte(tt.input)))
			if len(out) != len(tt.input) {
				t.Errorf("length changed: %d -> %d", len(tt.input), len(out))
			}
			for _, s := range tt.blanked {
				for i := range out {
					if i+len(s) <= len(out) {
						if out[i:i+len(s)] == s {
							t.Errorf("expected %q to be blanked but found it in output", s)
						}
					}
				}
			}
			for _, s := range tt.kept {
				found := false
				for i := range out {
					if i+len(s) <= len(out) && out[i:i+len(s)] == s {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected %q to be kept in output, not found", s)
				}
			}
		})
	}
}
