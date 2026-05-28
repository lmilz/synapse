package graph

import (
	"sync"
	"testing"
)

func TestAddNode(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		fileType string
	}{
		{"simple markdown", "notes/hello.md", "md"},
		{"deep path", "apps/synapse/src/main.rs", "rs"},
		{"no extension", "README", ""},
		{"dotfile", ".config/tool/settings", "settings"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewBrainGraph()
			n := g.AddNode(tt.path, tt.fileType)
			if n.Path != tt.path {
				t.Errorf("expected Path=%q, got %q", tt.path, n.Path)
			}
			if n.FileType != tt.fileType {
				t.Errorf("expected FileType=%q, got %q", tt.fileType, n.FileType)
			}
			if g.NodeCount() != 1 {
				t.Errorf("expected NodeCount=1, got %d", g.NodeCount())
			}
		})
	}
}

func TestAddNode_Duplicate(t *testing.T) {
	g := NewBrainGraph()
	first := g.AddNode("notes/hello.md", "md")
	second := g.AddNode("notes/hello.md", "different")
	if first != second {
		t.Error("AddNode should return the same pointer on duplicate")
	}
	if g.NodeCount() != 1 {
		t.Errorf("expected NodeCount=1, got %d", g.NodeCount())
	}
	if second.FileType != "md" {
		t.Errorf("duplicate AddNode should not overwrite, got FileType=%q", second.FileType)
	}
}

func TestAddEdge(t *testing.T) {
	tests := []struct {
		name   string
		source string
		target string
		typ    EdgeType
	}{
		{"wikilink", "notes/a.md", "notes/b.md", EdgeWikiLink},
		{"mdlink", "notes/a.md", "notes/b.md", EdgeMDLink},
		{"cinclude", "src/main.c", "include/foo.h", EdgeCInclude},
		{"rust use", "src/main.rs", "crate::utils::helpers", EdgeRustUse},
		{"rust mod", "src/main.rs", "helpers", EdgeRustMod},
		{"bazel dep", "src/BUILD", "//libs/foo:bar", EdgeBazelDep},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewBrainGraph()
			g.AddNode(tt.source, "test")
			g.AddNode(tt.target, "test")

			e := Edge{
				Source:     tt.source,
				Target:     tt.target,
				Type:       tt.typ,
				LineNumber: 42,
			}
			g.AddEdge(e)

			if g.EdgeCount() != 1 {
				t.Errorf("expected EdgeCount=1, got %d", g.EdgeCount())
			}

			edges := g.Edges()
			if len(edges) != 1 {
				t.Fatalf("expected 1 edge, got %d", len(edges))
			}
			if edges[0].Type != tt.typ {
				t.Errorf("expected Type=%q, got %q", tt.typ, edges[0].Type)
			}
			if !edges[0].Resolved {
				t.Error("edge should be Resolved when target node exists")
			}
		})
	}
}

func TestAddEdge_Duplicate(t *testing.T) {
	g := NewBrainGraph()
	g.AddNode("a.md", "md")
	g.AddNode("b.md", "md")

	e := Edge{Source: "a.md", Target: "b.md", Type: EdgeWikiLink}
	g.AddEdge(e)
	g.AddEdge(e) // duplicate

	if g.EdgeCount() != 1 {
		t.Errorf("duplicate edge should be ignored, got EdgeCount=%d", g.EdgeCount())
	}
}

func TestAddEdge_Unresolved(t *testing.T) {
	g := NewBrainGraph()
	g.AddNode("a.md", "md")
	// target b.md does not exist as a node
	e := Edge{Source: "a.md", Target: "b.md", Type: EdgeWikiLink}
	g.AddEdge(e)

	edges := g.Edges()
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	if edges[0].Resolved {
		t.Error("edge should be unresolved when target node does not exist")
	}
}

func TestAddEdge_AutoCreateSource(t *testing.T) {
	g := NewBrainGraph()
	g.AddNode("b.md", "md")
	e := Edge{Source: "a.md", Target: "b.md", Type: EdgeWikiLink}
	g.AddEdge(e)

	src, ok := g.Node("a.md")
	if !ok {
		t.Fatal("source node should have been auto-created")
	}
	if src.FileType != "md" {
		t.Errorf("expected auto-created FileType=md, got %q", src.FileType)
	}
	if len(src.Outgoing) != 1 {
		t.Errorf("expected 1 outgoing edge, got %d", len(src.Outgoing))
	}
}

func TestNodeDegree(t *testing.T) {
	g := NewBrainGraph()
	g.AddNode("center.md", "md")
	g.AddNode("a.md", "md")
	g.AddNode("b.md", "md")
	g.AddNode("c.md", "md")

	// center -> a, center -> b, center -> c  (outgoing: 3)
	g.AddEdge(Edge{Source: "center.md", Target: "a.md", Type: EdgeWikiLink})
	g.AddEdge(Edge{Source: "center.md", Target: "b.md", Type: EdgeWikiLink})
	g.AddEdge(Edge{Source: "center.md", Target: "c.md", Type: EdgeWikiLink})

	// a -> center, b -> center  (incoming: 2)
	g.AddEdge(Edge{Source: "a.md", Target: "center.md", Type: EdgeWikiLink})
	g.AddEdge(Edge{Source: "b.md", Target: "center.md", Type: EdgeWikiLink})

	center, _ := g.Node("center.md")
	if center.OutDegree() != 3 {
		t.Errorf("expected OutDegree=3, got %d", center.OutDegree())
	}
	if center.InDegree() != 2 {
		t.Errorf("expected InDegree=2, got %d", center.InDegree())
	}
	if center.Degree() != 5 {
		t.Errorf("expected Degree=5, got %d", center.Degree())
	}
}

func TestStats(t *testing.T) {
	g := NewBrainGraph()
	g.AddNode("a.md", "md")
	g.AddNode("b.md", "md")
	g.AddNode("c.rs", "rs")
	// orphan node with no edges
	g.AddNode("orphan.txt", "txt")

	g.AddEdge(Edge{Source: "a.md", Target: "b.md", Type: EdgeWikiLink})
	g.AddEdge(Edge{Source: "b.md", Target: "c.rs", Type: EdgeMDLink})
	// unresolved edge
	g.AddEdge(Edge{Source: "a.md", Target: "nonexistent.md", Type: EdgeWikiLink})

	s := g.Stats()

	if s.NodeCount != 4 {
		t.Errorf("expected NodeCount=4, got %d", s.NodeCount)
	}
	if s.EdgeCount != 3 {
		t.Errorf("expected EdgeCount=3, got %d", s.EdgeCount)
	}
	if s.ResolvedEdges != 2 {
		t.Errorf("expected ResolvedEdges=2, got %d", s.ResolvedEdges)
	}
	if s.OrphanCount != 1 {
		t.Errorf("expected OrphanCount=1, got %d", s.OrphanCount)
	}
	if s.NodesByType["md"] != 2 {
		t.Errorf("expected 2 md nodes, got %d", s.NodesByType["md"])
	}
	if s.NodesByType["rs"] != 1 {
		t.Errorf("expected 1 rs node, got %d", s.NodesByType["rs"])
	}
	if s.NodesByType["txt"] != 1 {
		t.Errorf("expected 1 txt node, got %d", s.NodesByType["txt"])
	}
	if s.EdgesByType[EdgeWikiLink] != 2 {
		t.Errorf("expected 2 wikilink edges, got %d", s.EdgesByType[EdgeWikiLink])
	}
	if s.EdgesByType[EdgeMDLink] != 1 {
		t.Errorf("expected 1 mdlink edge, got %d", s.EdgesByType[EdgeMDLink])
	}
}

func TestHubs(t *testing.T) {
	g := NewBrainGraph()
	// Create: a (degree 3), b (degree 2), c (degree 1), d (degree 0=orphan), e (degree 2)
	g.AddNode("a.md", "md")
	g.AddNode("b.md", "md")
	g.AddNode("c.md", "md")
	g.AddNode("d.md", "md")
	g.AddNode("e.md", "md")

	// a -> b, a -> c, a -> e  => a out=3
	g.AddEdge(Edge{Source: "a.md", Target: "b.md", Type: EdgeWikiLink})
	g.AddEdge(Edge{Source: "a.md", Target: "c.md", Type: EdgeWikiLink})
	g.AddEdge(Edge{Source: "a.md", Target: "e.md", Type: EdgeWikiLink})

	// b -> c  => b out=1, in=1 => degree=2
	g.AddEdge(Edge{Source: "b.md", Target: "c.md", Type: EdgeWikiLink})

	// c -> e  => c out=1, in=2 => degree=3
	g.AddEdge(Edge{Source: "c.md", Target: "e.md", Type: EdgeWikiLink})

	// d has no edges

	// e: in=2 => degree=2

	hubs := g.Hubs(0)
	if len(hubs) != 4 { // d is orphan, excluded
		t.Errorf("expected 4 hubs (orphan excluded), got %d", len(hubs))
	}

	// First hub should have highest degree
	top2 := g.Hubs(2)
	if len(top2) != 2 {
		t.Errorf("expected 2 hubs, got %d", len(top2))
	}
	// a has degree 3 (out=3), c has degree 3 (out=1, in=2)
	if top2[0].Degree < top2[1].Degree {
		t.Error("hubs should be sorted descending by degree")
	}
}

func TestOrphans(t *testing.T) {
	g := NewBrainGraph()
	g.AddNode("connected_a.md", "md")
	g.AddNode("connected_b.md", "md")
	g.AddNode("orphan_1.md", "md")
	g.AddNode("orphan_2.rs", "rs")

	g.AddEdge(Edge{Source: "connected_a.md", Target: "connected_b.md", Type: EdgeWikiLink})

	orphans := g.Orphans()
	if len(orphans) != 2 {
		t.Errorf("expected 2 orphans, got %d", len(orphans))
	}

	// Verify sorted by path
	if orphans[0].Path > orphans[1].Path {
		t.Error("orphans should be sorted by path")
	}

	paths := map[string]bool{}
	for _, o := range orphans {
		paths[o.Path] = true
	}
	if !paths["orphan_1.md"] || !paths["orphan_2.rs"] {
		t.Error("missing expected orphan paths")
	}
}

func TestConnectedComponents(t *testing.T) {
	g := NewBrainGraph()

	// Component 1: a -- b -- c (3 nodes)
	g.AddNode("comp1/a.md", "md")
	g.AddNode("comp1/b.md", "md")
	g.AddNode("comp1/c.md", "md")
	g.AddEdge(Edge{Source: "comp1/a.md", Target: "comp1/b.md", Type: EdgeWikiLink})
	g.AddEdge(Edge{Source: "comp1/b.md", Target: "comp1/c.md", Type: EdgeWikiLink})

	// Component 2: d -- e (2 nodes)
	g.AddNode("comp2/d.md", "md")
	g.AddNode("comp2/e.md", "md")
	g.AddEdge(Edge{Source: "comp2/d.md", Target: "comp2/e.md", Type: EdgeWikiLink})

	// Component 3: isolated orphan
	g.AddNode("comp3/orphan.md", "md")

	components := g.ConnectedComponents()
	if len(components) != 3 {
		t.Errorf("expected 3 components, got %d", len(components))
	}

	// Components are sorted by size descending
	if len(components[0]) != 3 {
		t.Errorf("expected largest component size=3, got %d", len(components[0]))
	}
	if len(components[1]) != 2 {
		t.Errorf("expected second component size=2, got %d", len(components[1]))
	}
	if len(components[2]) != 1 {
		t.Errorf("expected third component size=1, got %d", len(components[2]))
	}
}

func TestConnectedComponents_UnresolvedEdgeIgnored(t *testing.T) {
	g := NewBrainGraph()
	g.AddNode("a.md", "md")
	g.AddNode("b.md", "md")
	// Edge to nonexistent node should not create a ghost component
	g.AddEdge(Edge{Source: "a.md", Target: "nonexistent.md", Type: EdgeWikiLink})
	// No edge between a and b, so they are separate components

	components := g.ConnectedComponents()
	if len(components) != 2 {
		t.Errorf("expected 2 components (unresolved edge ignored), got %d", len(components))
	}
}

func TestThreadSafety(t *testing.T) {
	g := NewBrainGraph()
	const numGoroutines = 20
	const nodesPerGoroutine = 50
	const edgesPerGoroutine = 25

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			base := id * nodesPerGoroutine
			// Add nodes
			for j := 0; j < nodesPerGoroutine; j++ {
				path := "node_" + string(rune('0'+base+j%10)) + ".md"
				g.AddNode(path, "md")
			}
			// Add edges
			for j := 0; j < edgesPerGoroutine; j++ {
				src := "node_" + string(rune('0'+base+j%10)) + ".md"
				tgt := "node_" + string(rune('0'+(base+j+1)%10)) + ".md"
				g.AddEdge(Edge{Source: src, Target: tgt, Type: EdgeWikiLink})
			}
		}(i)
	}

	wg.Wait()

	// Basic sanity: we should have nodes and edges
	if g.NodeCount() == 0 {
		t.Error("expected some nodes after concurrent adds")
	}
	if g.EdgeCount() == 0 {
		t.Error("expected some edges after concurrent adds")
	}
	// No race detected by go test -race means the locking works
}

func TestEdgeKey(t *testing.T) {
	e := Edge{Source: "a.md", Target: "b.md", Type: EdgeWikiLink}
	expected := "a.md->b.md:markdown_wikilink"
	if e.Key() != expected {
		t.Errorf("expected Key=%q, got %q", expected, e.Key())
	}
}

func TestNodeName(t *testing.T) {
	n := &Node{Path: "deep/nested/path/file.md"}
	if n.Name() != "file.md" {
		t.Errorf("expected Name=file.md, got %q", n.Name())
	}
}

func TestEdgeTypeColor(t *testing.T) {
	tests := []struct {
		typ  EdgeType
		want string
	}{
		{EdgeMDLink, "#7aa2f7"},
		{EdgeWikiLink, "#0ece6a"},
		{EdgeCInclude, "#e0af68"},
		{EdgeRustUse, "#ff9e64"},
		{EdgeRustMod, "#f7768e"},
		{EdgeBazelDep, "#bb9af7"},
		{EdgeType("unknown"), "#c0caf5"},
	}

	for _, tt := range tests {
		t.Run(string(tt.typ), func(t *testing.T) {
			got := tt.typ.Color()
			if got != tt.want {
				t.Errorf("expected Color=%q, got %q", tt.want, got)
			}
		})
	}
}
