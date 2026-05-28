package crawler

import (
	"path/filepath"
	"strings"

	"codeberg.org/lmilz/synapse/internal/extract"
	"codeberg.org/lmilz/synapse/internal/graph"
)

// Resolver resolves raw references from extractors to concrete file paths
// by consulting the actual file tree.
type Resolver struct {
	nameLookup map[string]string // lowercase basename-no-ext -> relative path
	pathLookup map[string]string // label -> BUILD file path
	allFiles   map[string]bool   // set of all relative file paths (exact match fallback)
	root       string
}

// NewResolver builds lookup maps from a file list.
func NewResolver(root string, files []string) *Resolver {
	r := &Resolver{
		nameLookup: make(map[string]string),
		pathLookup: make(map[string]string),
		allFiles:   make(map[string]bool, len(files)),
		root:       root,
	}
	for _, f := range files {
		r.allFiles[f] = true

		// nameLookup: basename without extension, lowercased
		base := filepath.Base(f)
		ext := filepath.Ext(base)
		nameNoExt := strings.TrimSuffix(base, ext)
		key := strings.ToLower(nameNoExt)
		if _, exists := r.nameLookup[key]; !exists {
			r.nameLookup[key] = f
		}

		// BUILD/BUILD.bazel files for Bazel label resolution
		if base == "BUILD" || base == "BUILD.bazel" || strings.HasSuffix(base, ".bzl") {
			dir := filepath.Dir(f)
			r.pathLookup[dir] = f
			// Also register without trailing / for lookup convenience
			if dir == "." {
				r.pathLookup[""] = f
			}
		}
	}
	return r
}

// ResolveRawRef resolves a single raw reference to a concrete file path.
// sourcePath is the relative path of the file containing the reference.
func (r *Resolver) ResolveRawRef(ref extract.RawRef, sourcePath string) (string, bool) {
	switch ref.Type {
	case graph.EdgeWikiLink, graph.EdgeMDLink:
		return r.resolveNameRef(ref.Target, sourcePath)
	case graph.EdgeCInclude:
		return r.resolveInclude(ref.Target, sourcePath)
	case graph.EdgeRustUse:
		return r.resolveRustUse(ref.Target)
	case graph.EdgeRustMod:
		return r.resolveRustMod(ref.Target, sourcePath)
	case graph.EdgeBazelDep:
		return r.resolveBazel(ref.Target, sourcePath)
	}
	return ref.Target, false
}

func (r *Resolver) resolveNameRef(target, sourcePath string) (string, bool) {
	// Strip anchor
	if i := strings.IndexByte(target, '#'); i >= 0 {
		target = target[:i]
	}
	if target == "" {
		return "", false
	}

	// If target contains a path separator, try resolving as relative path from source
	if strings.Contains(target, "/") {
		sourceDir := filepath.Dir(sourcePath)
		candidate := filepath.Clean(filepath.Join(sourceDir, target))
		if r.allFiles[candidate] {
			return candidate, true
		}
		// Also check if it matches a file directly
		if r.allFiles[target] {
			return target, true
		}
	}

	// Try exact match against all files
	if r.allFiles[target] {
		return target, true
	}

	// Try name-based lookup: basename without extension, case-insensitive.
	// nameLookup keys are always extension-free (e.g. "beta", not "beta.md").
	base := filepath.Base(target)

	// First try the full basename as the key. This handles wiki-link targets
	// that are note titles containing dots, e.g. "Robert C. Martin - Clean Code",
	// where filepath.Ext would incorrectly extract ". Martin - Clean Code".
	if f, ok := r.nameLookup[strings.ToLower(base)]; ok {
		return f, true
	}

	// Then try after stripping what looks like a file extension. This handles
	// explicit [[note.md]] style references.
	ext := filepath.Ext(base)
	nameNoExt := strings.TrimSuffix(base, ext)
	key := strings.ToLower(nameNoExt)
	if f, ok := r.nameLookup[key]; ok {
		return f, true
	}

	// Last resort: append common doc extensions to the bare target and check
	// allFiles directly. Handles [[some-note]] where the file is some-note.md.
	for _, e := range []string{".md", ".txt", ".markdown"} {
		if r.allFiles[target+e] {
			return target + e, true
		}
	}

	return target, false
}

func (r *Resolver) resolveInclude(target, sourcePath string) (string, bool) {
	sourceDir := filepath.Dir(sourcePath)
	candidate := filepath.Clean(filepath.Join(sourceDir, target))
	if r.allFiles[candidate] {
		return candidate, true
	}
	// Also try root-level
	if r.allFiles[target] {
		return target, true
	}
	return target, false
}

func (r *Resolver) resolveRustUse(target string) (string, bool) {
	// Convert crate::path::to::module to path/to/module
	// Remove the crate/super/self prefix
	path := target
	for _, prefix := range []string{"crate::", "super::", "self::"} {
		if strings.HasPrefix(path, prefix) {
			path = strings.TrimPrefix(path, prefix)
			break
		}
	}

	// Replace :: with /
	path = strings.ReplaceAll(path, "::", "/")

	// Try path.rs
	candidate := path + ".rs"
	if r.allFiles[candidate] {
		return candidate, true
	}

	// Try path/mod.rs
	candidate = path + "/mod.rs"
	if r.allFiles[candidate] {
		return candidate, true
	}

	return target, false
}

func (r *Resolver) resolveRustMod(target, sourcePath string) (string, bool) {
	sourceDir := filepath.Dir(sourcePath)

	// Try sourceDir/target.rs
	candidate := filepath.Join(sourceDir, target+".rs")
	if r.allFiles[candidate] {
		return candidate, true
	}

	// Try sourceDir/target/mod.rs
	candidate = filepath.Join(sourceDir, target, "mod.rs")
	if r.allFiles[candidate] {
		return candidate, true
	}

	return target, false
}

func (r *Resolver) resolveBazel(target, sourcePath string) (string, bool) {
	// Parse Bazel label: //package:target, :target, @repo//package:target
	// We only resolve internal labels (//package:target or :target)
	target = strings.TrimSpace(target)

	// External repo references can't be resolved
	if strings.HasPrefix(target, "@") {
		return target, false
	}

	var pkg string
	if strings.HasPrefix(target, "//") {
		// //package:target
		rest := target[2:]
		if idx := strings.IndexByte(rest, ':'); idx >= 0 {
			pkg = rest[:idx]
		} else {
			// //package is shorthand for //package:package
			pkg = rest
		}
	} else if strings.HasPrefix(target, ":") {
		// :target refers to same package as source
		pkg = filepath.Dir(sourcePath)
	} else {
		return target, false
	}

	// Normalize: remove leading ./
	pkg = strings.TrimPrefix(pkg, "./")

	// Look up the BUILD file in that package
	if f, ok := r.pathLookup[pkg]; ok {
		return f, true
	}

	// Also try looking up by just the directory path
	// The BUILD file might be BUILD or BUILD.bazel
	candidates := []string{
		filepath.Join(pkg, "BUILD"),
		filepath.Join(pkg, "BUILD.bazel"),
	}
	for _, c := range candidates {
		if r.allFiles[c] {
			return c, true
		}
	}

	return target, false
}
