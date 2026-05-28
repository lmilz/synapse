// Package graph defines the core data model of the Synapse backend: nodes
// (files) and edges (references between files).
//
// The model is intentionally in-memory and dependency-free. Adjacency lists
// per node are sufficient for realistic monorepo sizes without a graph DB.
package graph

import (
	"path/filepath"
	"sort"
	"sync"
)

// EdgeType classifies the kind of reference between two files.
type EdgeType string

const (
	EdgeWikiLink EdgeType = "markdown_wikilink"
	EdgeMDLink   EdgeType = "markdown_link"
	EdgeCInclude EdgeType = "c_include"
	EdgeRustUse  EdgeType = "rust_use"
	EdgeRustMod  EdgeType = "rust_mod"
	EdgeBazelDep EdgeType = "bazel_dep"
)

// AllEdgeTypes lists all known types for iteration (e.g. statistics).
var AllEdgeTypes = []EdgeType{
	EdgeMDLink,
	EdgeWikiLink,
	EdgeCInclude,
	EdgeRustUse,
	EdgeRustMod,
	EdgeBazelDep,
}

// Color returns the display colour for this edge type (passed through to the
// frontend JSON rendering).
func (t EdgeType) Color() string {
	switch t {
	case EdgeMDLink:
		return "#7aa2f7"
	case EdgeWikiLink:
		return "#0ece6a"
	case EdgeCInclude:
		return "#e0af68"
	case EdgeRustUse:
		return "#ff9e64"
	case EdgeRustMod:
		return "#f7768e"
	case EdgeBazelDep:
		return "#bb9af7"
	default:
		return "#c0caf5"
	}
}

// Edge represents a directed reference from Source to Target.
// Both Source and Target are relative paths from the repo root.
// Resolved == false means Target could not be mapped to a file (e.g. a dead
// wiki-link or a system #include).
type Edge struct {
	Source     string   `json:"source"`
	Target     string   `json:"target"`
	Type       EdgeType `json:"type"`
	LineNumber int      `json:"line_number,omitempty"`
	Resolved   bool     `json:"resolved"`
}

// Key returns a stable identifier used for deduplication.
func (e Edge) Key() string {
	return e.Source + "->" + e.Target + ":" + string(e.Type)
}

// Node represents a single file in the repository.
// Outgoing and Incoming are populated by the graph; do not set directly.
// Tags is populated from YAML frontmatter for Markdown files.
type Node struct {
	Path     string   `json:"path"`
	FileType string   `json:"file_type"`
	Tags     []string `json:"tags,omitempty"`
	Outgoing []Edge   `json:"outgoing"`
	Incoming []Edge   `json:"incoming"`
}

// Name returns the basename of the path.
func (n *Node) Name() string {
	return filepath.Base(n.Path)
}

// Degree returns the sum of in-degree and out-degree.
func (n *Node) Degree() int {
	return len(n.Outgoing) + len(n.Incoming)
}

// InDegree returns the number of incoming edges.
func (n *Node) InDegree() int {
	return len(n.Incoming)
}

// OutDegree returns the number of outgoing edges.
func (n *Node) OutDegree() int {
	return len(n.Outgoing)
}

// BrainGraph holds all nodes and edges of the repository. It is thread-safe
// for concurrent ingestion from the crawler. After the crawl completes the
// graph is effectively read-only and the API reads from it without locking.
type BrainGraph struct {
	nodes map[string]*Node
	edges map[string]*Edge
	mu    sync.RWMutex
}

// NewBrainGraph creates an empty graph.
func NewBrainGraph() *BrainGraph {
	return &BrainGraph{
		nodes: make(map[string]*Node),
		edges: make(map[string]*Edge),
	}
}

// AddNode adds a node if it does not already exist and returns it.
func (g *BrainGraph) AddNode(path, fileType string) *Node {
	g.mu.Lock()
	defer g.mu.Unlock()
	if n, ok := g.nodes[path]; ok {
		return n
	}
	n := &Node{Path: path, FileType: fileType, Outgoing: []Edge{}, Incoming: []Edge{}}
	g.nodes[path] = n
	return n
}

// AddEdge adds an edge. Duplicate edges (same Source/Target/Type) are ignored.
// The Resolved flag is set based on whether Target exists as a node in the
// graph at the time of insertion.
func (g *BrainGraph) AddEdge(e Edge) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, exists := g.edges[e.Key()]; exists {
		return
	}
	_, e.Resolved = g.nodes[e.Target]
	g.edges[e.Key()] = &e

	src, ok := g.nodes[e.Source]
	if !ok {
		// Should rarely happen; crawler normally adds nodes before edges.
		src = &Node{Path: e.Source, FileType: extOf(e.Source), Outgoing: []Edge{}, Incoming: []Edge{}}
		g.nodes[e.Source] = src
	}
	src.Outgoing = append(src.Outgoing, e)

	if tgt, ok := g.nodes[e.Target]; ok {
		tgt.Incoming = append(tgt.Incoming, e)
	}
}

// SetNodeTags sets the tags for an existing node. Safe for concurrent use.
func (g *BrainGraph) SetNodeTags(path string, tags []string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if n, ok := g.nodes[path]; ok {
		n.Tags = tags
	}
}

// Node returns a node by path (nil if not present).
func (g *BrainGraph) Node(path string) (*Node, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	n, ok := g.nodes[path]
	return n, ok
}

// Nodes returns a sorted copy of all nodes (stable order).
func (g *BrainGraph) Nodes() []*Node {
	g.mu.RLock()
	defer g.mu.RUnlock()
	out := make([]*Node, 0, len(g.nodes))
	for _, n := range g.nodes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// Edges returns a sorted copy of all edges.
func (g *BrainGraph) Edges() []Edge {
	g.mu.RLock()
	defer g.mu.RUnlock()
	out := make([]Edge, 0, len(g.edges))
	for _, e := range g.edges {
		out = append(out, *e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key() < out[j].Key() })
	return out
}

// NodeCount is a cheap accessor for stats.
func (g *BrainGraph) NodeCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.nodes)
}

// EdgeCount is a cheap accessor for stats.
func (g *BrainGraph) EdgeCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.edges)
}

// extOf extracts the file extension without the leading dot.
func extOf(p string) string {
	ext := filepath.Ext(p)
	if len(ext) > 0 && ext[0] == '.' {
		return ext[1:]
	}
	return ext
}
