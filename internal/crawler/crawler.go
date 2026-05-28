// Package crawler walks a monorepo recursively, dispatches the appropriate
// extractors per file, resolves raw references against the actual file tree,
// and returns a fully populated BrainGraph.
//
// Parallelism: a worker-pool pattern is used. One goroutine lists files; N
// workers read and extract. Graph ingestion is thread-safe.
package crawler

import "strings"

// Config configures a single crawl run.
type Config struct {
	// Root is the monorepo root. Relative paths are made absolute internally.
	Root string
	// Workers is the number of parallel file readers. 0 means runtime.NumCPU().
	Workers int
	// MaxFileSize skips files larger than this (bytes). 0 means no limit.
	// A sensible default is 5 MiB.
	MaxFileSize int64
	// IgnoreDirs lists directory names to skip entirely. Defaults to
	// DefaultIgnoreDirs when nil.
	IgnoreDirs []string
}

// DefaultIgnoreDirs is the default list of directory names to skip.
// Bazel's per-workspace convenience symlink ("bazel-<workspace>") is not
// listed because the walker uses filepath.Walk, which does not follow
// symlinks — the symlinks appear as non-directory entries and are filtered
// out by shouldIndex.
var DefaultIgnoreDirs = []string{
	".git", ".hg", ".svn", "node_modules", "vendor", "target",
	"build", "dist", "__pycache__", ".pytest_cache", ".mypy_cache",
	"bazel-bin", "bazel-out", "bazel-testlogs",
	".venv", "venv",
}

// IndexableExtensions is the set of file extensions (lowercase, with leading
// dot) that should be indexed as graph nodes. Files with other extensions are
// silently skipped, keeping the graph focused on source and doc files and
// avoiding noise from binaries, object files, generated artefacts, etc.
var IndexableExtensions = map[string]bool{
	// Documentation
	".md": true, ".txt": true, ".rst": true,
	// C/C++
	".c": true, ".h": true, ".cpp": true, ".hpp": true,
	".cc": true, ".hh": true, ".cxx": true, ".hxx": true, ".inl": true,
	// Rust
	".rs": true,
	// Python
	".py": true,
	// Go
	".go": true,
	// Scripting / config
	".lua": true,
	".toml": true, ".yaml": true, ".yml": true, ".json": true,
	// Bazel / Starlark
	".bzl": true, ".bazel": true,
	// Web
	".js": true, ".ts": true,
}

// IndexableNames is the set of exact filenames indexed regardless of extension.
// Covers extension-less Bazel and Cargo files.
var IndexableNames = map[string]bool{
	"BUILD":        true,
	"BUILD.bazel":  true,
	"WORKSPACE":    true,
	"MODULE.bazel": true,
	"Cargo.toml":   true,
}

// shouldIndex reports whether a relative file path should be included as a
// graph node based on its extension or exact basename.
func shouldIndex(relPath string) bool {
	base := lastSegment(relPath)
	if IndexableNames[base] {
		return true
	}
	// filepath.Ext already includes the leading dot; ToLower for robustness.
	ext := strings.ToLower(extOf(relPath))
	return ext != "" && IndexableExtensions[ext]
}

func lastSegment(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[i+1:]
		}
	}
	return p
}

func extOf(p string) string {
	base := lastSegment(p)
	for i := len(base) - 1; i >= 0; i-- {
		if base[i] == '.' {
			if i == 0 {
				return "" // dotfile, no real extension
			}
			return base[i:]
		}
	}
	return ""
}
