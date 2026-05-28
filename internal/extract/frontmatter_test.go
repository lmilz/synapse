package extract

import (
	"reflect"
	"testing"
)

func TestTagsOf(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name: "inline list",
			content: `---
id: test
tags: [software-engineering, go, clean-code]
---
body`,
			want: []string{"software-engineering", "go", "clean-code"},
		},
		{
			name: "block list",
			content: `---
id: test
tags:
  - software-engineering
  - go
---
body`,
			want: []string{"software-engineering", "go"},
		},
		{
			name: "single tag bare value",
			content: `---
tags: software-engineering
---
body`,
			want: []string{"software-engineering"},
		},
		{
			name: "quoted tags in inline list",
			content: `---
tags: ["c++", "software-engineering"]
---
body`,
			want: []string{"c++", "software-engineering"},
		},
		{
			name: "no frontmatter",
			content: `Just a markdown file without frontmatter.

[[some-link]]`,
			want: nil,
		},
		{
			name: "frontmatter without tags field",
			content: `---
id: test
title: "Some Note"
---
body`,
			want: nil,
		},
		{
			name: "empty tags list",
			content: `---
tags: []
---
body`,
			want: nil,
		},
		{
			name: "tags with spaces after colon",
			content: `---
tags: [finanzbildung, etf, steuern]
---
body`,
			want: []string{"finanzbildung", "etf", "steuern"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TagsOf([]byte(tt.content))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %v\nwant %v", got, tt.want)
			}
		})
	}
}
