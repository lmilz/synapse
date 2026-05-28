package crawler

import (
	"os"
	"path/filepath"
	"sort"
)

// Walk traverses root directory recursively, skipping ignoreDirs and dot-prefixed dirs.
// Returns sorted list of relative file paths.
func Walk(root string, ignoreDirs []string) ([]string, error) {
	var files []string
	ignoreSet := make(map[string]bool, len(ignoreDirs))
	for _, d := range ignoreDirs {
		ignoreSet[d] = true
	}

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip inaccessible files
		}
		if info.IsDir() {
			name := info.Name()
			if ignoreSet[name] || (len(name) > 0 && name[0] == '.' && name != ".") {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		files = append(files, rel)
		return nil
	})

	if err != nil {
		return nil, err
	}

	sort.Strings(files)
	return files, nil
}
