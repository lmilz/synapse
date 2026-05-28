package crawler

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"codeberg.org/lmilz/synapse/internal/extract"
	"codeberg.org/lmilz/synapse/internal/graph"
)

func TestWalk(t *testing.T) {
	root := t.TempDir()

	// Create a realistic directory structure
	createFile(t, root, "README.md", "# Hello")
	createFile(t, root, "notes/alpha.md", "[[beta]]")
	createFile(t, root, "notes/beta.md", "[[alpha]]")
	createFile(t, root, "src/main.rs", "mod helpers;")
	createFile(t, root, "src/helpers.rs", "use crate::utils;")
	createFile(t, root, ".git/config", "[core]")         // should be skipped (dot dir)
	createFile(t, root, "node_modules/pkg/index.js", "")   // should be skipped (ignored dir)
	createFile(t, root, "vendor/lib/foo.go", "")           // should be skipped (ignored dir)
	createFile(t, root, "build/output.o", "")              // should be skipped (ignored dir)

	files, err := Walk(root, DefaultIgnoreDirs)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	// Verify we have all expected files
	expected := []string{
		"README.md",
		"notes/alpha.md",
		"notes/beta.md",
		"src/helpers.rs",
		"src/main.rs",
	}
	sort.Strings(expected)

	if len(files) != len(expected) {
		t.Errorf("expected %d files, got %d\nfiles: %v", len(expected), len(files), files)
	}

	for i, f := range files {
		if i < len(expected) && f != expected[i] {
			t.Errorf("file[%d]: expected %q, got %q", i, expected[i], f)
		}
	}
}

func TestWalk_EmptyRoot(t *testing.T) {
	root := t.TempDir()
	files, err := Walk(root, nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("expected 0 files for empty root, got %d", len(files))
	}
}

func TestWalk_CustomIgnoreDirs(t *testing.T) {
	root := t.TempDir()
	createFile(t, root, "keep.txt", "data")
	createFile(t, root, "logs/debug.log", "log entry")
	createFile(t, root, "tmp/cache.dat", "cache")

	files, err := Walk(root, []string{"logs", "tmp"})
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}
	if len(files) != 1 || files[0] != "keep.txt" {
		t.Errorf("expected only keep.txt, got %v", files)
	}
}

func TestResolverWikiLink(t *testing.T) {
	files := []string{
		"notes/alpha.md",
		"notes/beta.md",
		"notes/gamma.md",
		"readme.md",
	}
	r := NewResolver("/repo", files)

	tests := []struct {
		name       string
		target     string
		sourcePath string
		wantPath   string
		wantOK     bool
	}{
		{
			name:       "exact name match",
			target:     "beta",
			sourcePath: "notes/alpha.md",
			wantPath:   "notes/beta.md",
			wantOK:     true,
		},
		{
			name:       "exact name match different case",
			target:     "Gamma",
			sourcePath: "notes/alpha.md",
			wantPath:   "notes/gamma.md",
			wantOK:     true,
		},
		{
			name:       "with .md extension",
			target:     "beta.md",
			sourcePath: "notes/alpha.md",
			wantPath:   "notes/beta.md",
			wantOK:     true,
		},
		{
			name:       "relative path match",
			target:     "../readme.md",
			sourcePath: "notes/alpha.md",
			wantPath:   "readme.md",
			wantOK:     true,
		},
		{
			name:       "nonexistent target",
			target:     "nonexistent",
			sourcePath: "notes/alpha.md",
			wantPath:   "nonexistent",
			wantOK:     false,
		},
		{
			name:       "markdown link type",
			target:     "beta",
			sourcePath: "notes/alpha.md",
			wantPath:   "notes/beta.md",
			wantOK:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var refType graph.EdgeType = graph.EdgeWikiLink
			if tt.name == "markdown link type" {
				refType = graph.EdgeMDLink
			}
			ref := extract.RawRef{Target: tt.target, Type: refType}
			gotPath, gotOK := r.ResolveRawRef(ref, tt.sourcePath)
			if gotPath != tt.wantPath {
				t.Errorf("path: got %q, want %q", gotPath, tt.wantPath)
			}
			if gotOK != tt.wantOK {
				t.Errorf("ok: got %v, want %v", gotOK, tt.wantOK)
			}
		})
	}
}

func TestResolverInclude(t *testing.T) {
	files := []string{
		"src/main.c",
		"include/foo.h",
		"include/baz.h",
		"config.h",
	}
	r := NewResolver("/repo", files)

	tests := []struct {
		name       string
		target     string
		sourcePath string
		wantPath   string
		wantOK     bool
	}{
		{
			name:       "relative include from src",
			target:     "../include/foo.h",
			sourcePath: "src/main.c",
			wantPath:   "include/foo.h",
			wantOK:     true,
		},
		{
			name:       "same-directory include",
			target:     "baz.h",
			sourcePath: "include/foo.h",
			wantPath:   "include/baz.h",
			wantOK:     true,
		},
		{
			name:       "root-level include (exact match in allFiles)",
			target:     "config.h",
			sourcePath: "src/main.c",
			wantPath:   "config.h",
			wantOK:     true,
		},
		{
			name:       "nonexistent include",
			target:     "missing.h",
			sourcePath: "src/main.c",
			wantPath:   "missing.h",
			wantOK:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref := extract.RawRef{Target: tt.target, Type: graph.EdgeCInclude}
			gotPath, gotOK := r.ResolveRawRef(ref, tt.sourcePath)
			if gotPath != tt.wantPath {
				t.Errorf("path: got %q, want %q", gotPath, tt.wantPath)
			}
			if gotOK != tt.wantOK {
				t.Errorf("ok: got %v, want %v", gotOK, tt.wantOK)
			}
		})
	}
}

func TestResolverRustUse(t *testing.T) {
	// resolveRustUse strips crate::/super::/self:: prefix then replaces :: with /,
	// then tries path.rs and path/mod.rs. No sourceDir prepended.
	// So root-level files work best.
	files := []string{
		"main.rs",
		"utils.rs",
		"deep/nested/module.rs",
		"deep/nested/mod.rs",
	}
	r := NewResolver("/repo", files)

	tests := []struct {
		name     string
		target   string
		wantPath string
		wantOK   bool
	}{
		{
			name:     "simple use resolves to file",
			target:   "crate::utils",
			wantPath: "utils.rs",
			wantOK:   true,
		},
		{
			name:     "deep use resolves to file",
			target:   "crate::deep::nested::module",
			wantPath: "deep/nested/module.rs",
			wantOK:   true,
		},
		{
			name:     "use resolves to mod.rs",
			target:   "crate::deep::nested",
			wantPath: "deep/nested/mod.rs",
			wantOK:   true,
		},
		{
			name:     "unresolvable use",
			target:   "crate::nonexistent",
			wantPath: "crate::nonexistent",
			wantOK:   false,
		},
		{
			name:     "super use (prefix stripped, same as crate)",
			target:   "super::utils",
			wantPath: "utils.rs",
			wantOK:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref := extract.RawRef{Target: tt.target, Type: graph.EdgeRustUse}
			gotPath, gotOK := r.ResolveRawRef(ref, "main.rs")
			if gotPath != tt.wantPath {
				t.Errorf("path: got %q, want %q", gotPath, tt.wantPath)
			}
			if gotOK != tt.wantOK {
				t.Errorf("ok: got %v, want %v", gotOK, tt.wantOK)
			}
		})
	}
}

func TestResolverRustMod(t *testing.T) {
	files := []string{
		"src/main.rs",
		"src/helpers.rs",
		"src/api/mod.rs",
	}
	r := NewResolver("/repo", files)

	tests := []struct {
		name       string
		target     string
		sourcePath string
		wantPath   string
		wantOK     bool
	}{
		{
			name:       "mod resolves to .rs",
			target:     "helpers",
			sourcePath: "src/main.rs",
			wantPath:   "src/helpers.rs",
			wantOK:     true,
		},
		{
			name:       "mod resolves to mod.rs",
			target:     "api",
			sourcePath: "src/main.rs",
			wantPath:   "src/api/mod.rs",
			wantOK:     true,
		},
		{
			name:       "unresolvable mod",
			target:     "missing",
			sourcePath: "src/main.rs",
			wantPath:   "missing",
			wantOK:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref := extract.RawRef{Target: tt.target, Type: graph.EdgeRustMod}
			gotPath, gotOK := r.ResolveRawRef(ref, tt.sourcePath)
			if gotPath != tt.wantPath {
				t.Errorf("path: got %q, want %q", gotPath, tt.wantPath)
			}
			if gotOK != tt.wantOK {
				t.Errorf("ok: got %v, want %v", gotOK, tt.wantOK)
			}
		})
	}
}

func TestResolverBazel(t *testing.T) {
	files := []string{
		"libs/foo/BUILD",
		"libs/bar/BUILD.bazel",
		"apps/myapp/BUILD",
		"BUILD",
	}
	r := NewResolver("/repo", files)

	tests := []struct {
		name       string
		target     string
		sourcePath string
		wantPath   string
		wantOK     bool
	}{
		{
			name:       "absolute label resolves to BUILD",
			target:     "//libs/foo:lib",
			sourcePath: "apps/myapp/BUILD",
			wantPath:   "libs/foo/BUILD",
			wantOK:     true,
		},
		{
			name:       "absolute label resolves to BUILD.bazel",
			target:     "//libs/bar:lib",
			sourcePath: "apps/myapp/BUILD",
			wantPath:   "libs/bar/BUILD.bazel",
			wantOK:     true,
		},
		{
			name:       "absolute shorthand label",
			target:     "//libs/foo",
			sourcePath: "apps/myapp/BUILD",
			wantPath:   "libs/foo/BUILD",
			wantOK:     true,
		},
		{
			name:       "local label resolves to same package BUILD",
			target:     ":helper",
			sourcePath: "apps/myapp/BUILD",
			wantPath:   "apps/myapp/BUILD",
			wantOK:     true,
		},
		{
			name:       "root-level label",
			target:     "//:root_target",
			sourcePath: "libs/foo/BUILD",
			wantPath:   "BUILD",
			wantOK:     true,
		},
		{
			name:       "external repo unresolved",
			target:     "@rules_rust//rust:defs.bzl",
			sourcePath: "libs/foo/BUILD",
			wantPath:   "@rules_rust//rust:defs.bzl",
			wantOK:     false,
		},
		{
			name:       "nonexistent package",
			target:     "//nonexistent:target",
			sourcePath: "apps/myapp/BUILD",
			wantPath:   "//nonexistent:target",
			wantOK:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ref := extract.RawRef{Target: tt.target, Type: graph.EdgeBazelDep}
			gotPath, gotOK := r.ResolveRawRef(ref, tt.sourcePath)
			if gotPath != tt.wantPath {
				t.Errorf("path: got %q, want %q", gotPath, tt.wantPath)
			}
			if gotOK != tt.wantOK {
				t.Errorf("ok: got %v, want %v", gotOK, tt.wantOK)
			}
		})
	}
}

func TestResolverBazel_FallbackToAllFiles(t *testing.T) {
	// Test that the fallback to allFiles works when pathLookup doesn't have the BUILD file directly
	files := []string{
		"pkg/BUILD",
		"pkg/sub/BUILD",
	}
	r := NewResolver("/repo", files)

	// This should find pkg/sub/BUILD even though pathLookup only has "pkg"
	ref := extract.RawRef{Target: "//pkg/sub:target", Type: graph.EdgeBazelDep}
	gotPath, gotOK := r.ResolveRawRef(ref, "anywhere/BUILD")
	if !gotOK || gotPath != "pkg/sub/BUILD" {
		t.Errorf("expected pkg/sub/BUILD (ok=true), got %q (ok=%v)", gotPath, gotOK)
	}
}

func TestResolver_UnknownType(t *testing.T) {
	r := NewResolver("/repo", []string{"a.md"})
	ref := extract.RawRef{Target: "something", Type: "unknown_type"}
	gotPath, gotOK := r.ResolveRawRef(ref, "a.md")
	if gotOK {
		t.Error("unknown type should not resolve")
	}
	if gotPath != "something" {
		t.Errorf("expected raw target returned, got %q", gotPath)
	}
}

// Helper: create a file with directories in a temp root.
func createFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	fullPath := filepath.Join(root, relPath)
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("failed to create dir %s: %v", dir, err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write file %s: %v", fullPath, err)
	}
}
