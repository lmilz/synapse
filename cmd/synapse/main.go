package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"

	"codeberg.org/lmilz/synapse/api"
	"codeberg.org/lmilz/synapse/internal/crawler"
	"codeberg.org/lmilz/synapse/internal/graph"
)

const usage = `synapse — Knowledge Graph Engine

Usage:
  synapse graph <root> [flags]       Crawl and analyze a repository
  synapse serve <root> [--port 8080] Start API server and frontend

Graph flags:
  --stats       Show detailed statistics (edge types, file types)
  --hubs <n>    Show top N hub nodes (most connected)
  --export <file>  Export graph as JSON to file
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "graph":
		cmdGraph(os.Args[2:])
	case "serve":
		cmdServe(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		fmt.Print(usage)
		os.Exit(1)
	}
}

func cmdGraph(args []string) {
	var (
		stats   bool
		hubs    int
		export  string
		workers int
	)
	fs := flag.NewFlagSet("graph", flag.ExitOnError)
	fs.BoolVar(&stats, "stats", false, "Show detailed statistics")
	fs.IntVar(&hubs, "hubs", 0, "Show top N hubs")
	fs.StringVar(&export, "export", "", "Export graph as JSON to file")
	fs.IntVar(&workers, "workers", 0, "Number of worker goroutines (0=auto)")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "graph: missing root directory")
		os.Exit(1)
	}

	root := fs.Arg(0)
	g := runCrawl(root, workers)

	s := g.Stats()

	if stats || (hubs <= 0 && export == "") {
		printDetailedStats(s)
	} else {
		printBasicStats(s)
	}

	if hubs > 0 {
		printHubs(g, hubs)
	}

	if export != "" {
		if err := exportGraph(g, export); err != nil {
			fmt.Fprintf(os.Stderr, "export error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Graph exported to %s\n", export)
	}
}

func cmdServe(args []string) {
	port := 8080
	workers := 0
	host := "127.0.0.1"
	allowOrigin := ""
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	fs.IntVar(&port, "port", 8080, "Port to listen on")
	fs.IntVar(&workers, "workers", 0, "Number of worker goroutines (0=auto)")
	fs.StringVar(&host, "host", "127.0.0.1", "Interface to bind (use 0.0.0.0 to expose on the network)")
	fs.StringVar(&allowOrigin, "cors-origin", "", "Value for Access-Control-Allow-Origin (empty = no CORS header)")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "serve: missing root directory")
		os.Exit(1)
	}

	root := fs.Arg(0)
	g := runCrawl(root, workers)

	s := g.Stats()
	fmt.Printf("Nodes: %d, Edges: %d\n", s.NodeCount, s.EdgeCount)

	server := api.NewServer(g, api.ServerOptions{AllowOrigin: allowOrigin})
	addr := host + ":" + strconv.Itoa(port)
	fmt.Printf("Starting server on http://%s\n", addr)
	if err := server.Start(addr); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

func runCrawl(root string, workers int) *graph.BrainGraph {
	fmt.Printf("Crawling %s ...\n", root)
	cfg := crawler.Config{
		Root:    root,
		Workers: workers,
	}
	g, err := crawler.Crawl(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "crawl error: %v\n", err)
		os.Exit(1)
	}
	return g
}

func printBasicStats(s graph.Stats) {
	fmt.Printf("Nodes: %d\n", s.NodeCount)
	fmt.Printf("Edges: %d (%d resolved, %d unresolved)\n",
		s.EdgeCount, s.ResolvedEdges, s.EdgeCount-s.ResolvedEdges)
	fmt.Printf("Orphans: %d\n", s.OrphanCount)
	fmt.Printf("Connected components: %d\n", s.Components)
}

func printDetailedStats(s graph.Stats) {
	printBasicStats(s)

	fmt.Println("\nEdge types:")
	for _, t := range graph.AllEdgeTypes {
		if n := s.EdgesByType[t]; n > 0 {
			fmt.Printf("  %s: %d\n", t, n)
		}
	}

	fmt.Println("\nFile types:")
	for ft, n := range s.NodesByType {
		if ft == "" {
			fmt.Printf("  (no-ext): %d\n", n)
		} else {
			fmt.Printf("  %s: %d\n", ft, n)
		}
	}
}

func printHubs(g *graph.BrainGraph, n int) {
	hubs := g.Hubs(n)
	if len(hubs) == 0 {
		fmt.Println("\nNo hubs found (no connected nodes).")
		return
	}
	fmt.Printf("\nTop %d hubs:\n", len(hubs))
	for i, h := range hubs {
		fmt.Printf("  %d. %s (degree: %d, in: %d, out: %d)\n",
			i+1, h.Path, h.Degree, h.InDegree, h.OutDegree)
	}
}

func exportGraph(g *graph.BrainGraph, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	export := struct {
		Nodes []*graph.Node `json:"nodes"`
		Edges []graph.Edge  `json:"edges"`
	}{
		Nodes: g.Nodes(),
		Edges: g.Edges(),
	}

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(export)
}
