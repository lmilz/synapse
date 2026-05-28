package crawler

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"codeberg.org/lmilz/synapse/internal/extract"
	"codeberg.org/lmilz/synapse/internal/graph"
)

type fileJob struct {
	path string
}

type fileResult struct {
	path string
	refs []extract.RawRef
	tags []string // YAML frontmatter tags, populated for .md files only
}

// Crawl walks the filesystem at cfg.Root, reads each indexable file, extracts
// references, resolves them against the file tree, and returns a fully
// populated BrainGraph.
//
// Only files matching IndexableExtensions or IndexableNames are added as nodes
// and sent to workers. Unreadable files are silently skipped rather than
// aborting the crawl.
func Crawl(cfg Config) (*graph.BrainGraph, error) {
	if cfg.Workers <= 0 {
		cfg.Workers = runtime.NumCPU()
	}
	if cfg.MaxFileSize <= 0 {
		cfg.MaxFileSize = 5 * 1024 * 1024 // 5 MiB default
	}
	if cfg.IgnoreDirs == nil {
		cfg.IgnoreDirs = DefaultIgnoreDirs
	}

	// Walk the directory tree.
	allFiles, err := Walk(cfg.Root, cfg.IgnoreDirs)
	if err != nil {
		return nil, fmt.Errorf("walk: %w", err)
	}

	// Filter to indexable files only.
	files := make([]string, 0, len(allFiles))
	for _, f := range allFiles {
		if shouldIndex(f) {
			files = append(files, f)
		}
	}

	// Build graph and add all indexable file nodes.
	g := graph.NewBrainGraph()
	for _, f := range files {
		ext := extOf(f)
		if len(ext) > 0 && ext[0] == '.' {
			ext = ext[1:] // strip leading dot for file_type field
		}
		g.AddNode(f, ext)
	}

	// Create resolver from the filtered file list.
	resolver := NewResolver(cfg.Root, files)

	// Worker pool: buffered channels sized to the filtered file count.
	jobs := make(chan fileJob, len(files))
	results := make(chan fileResult, len(files))

	var wg sync.WaitGroup
	for i := 0; i < cfg.Workers; i++ {
		wg.Add(1)
		go crawlWorker(cfg, jobs, results, &wg)
	}

	for _, f := range files {
		jobs <- fileJob{path: f}
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results: set tags and add edges to the graph.
	for res := range results {
		if len(res.tags) > 0 {
			g.SetNodeTags(res.path, res.tags)
		}
		for _, ref := range res.refs {
			target, resolved := resolver.ResolveRawRef(ref, res.path)
			g.AddEdge(graph.Edge{
				Source:     res.path,
				Target:     target,
				Type:       ref.Type,
				LineNumber: ref.LineNumber,
				Resolved:   resolved,
			})
		}
	}

	return g, nil
}

func crawlWorker(cfg Config, jobs <-chan fileJob, results chan<- fileResult, wg *sync.WaitGroup) {
	defer wg.Done()

	absRoot, err := filepath.Abs(cfg.Root)
	if err != nil {
		// Root was already validated by Walk; drain jobs defensively.
		for range jobs {
		}
		return
	}

	for job := range jobs {
		absPath := filepath.Join(absRoot, job.path)

		info, err := os.Stat(absPath)
		if err != nil {
			continue // skip unreadable / disappeared files
		}

		if cfg.MaxFileSize > 0 && info.Size() > cfg.MaxFileSize {
			continue // skip oversized files
		}

		content, err := os.ReadFile(absPath)
		if err != nil {
			continue // skip unreadable files
		}

		// Dispatch by extension, then by exact basename (e.g. BUILD).
		ext := extOf(job.path)
		if len(ext) > 0 && ext[0] == '.' {
			ext = ext[1:]
		}
		base := lastSegment(job.path)

		var allRefs []extract.RawRef
		for _, ex := range extract.ByExtension[ext] {
			allRefs = append(allRefs, ex.Extract(content)...)
		}
		for _, ex := range extract.ByName[base] {
			allRefs = append(allRefs, ex.Extract(content)...)
		}

		// Extract YAML frontmatter tags from Markdown files.
		var tags []string
		if ext == "md" {
			tags = extract.TagsOf(content)
		}

		results <- fileResult{path: job.path, refs: allRefs, tags: tags}
	}
}
