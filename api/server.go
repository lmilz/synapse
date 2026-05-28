package api

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"codeberg.org/lmilz/synapse/internal/graph"
)

//go:embed frontend/*
var frontendFiles embed.FS

// ServerOptions configures optional behavior of the API server.
type ServerOptions struct {
	// AllowOrigin, when non-empty, is sent as the Access-Control-Allow-Origin
	// header on /api responses. Empty disables CORS entirely — appropriate
	// for the default localhost-only bind.
	AllowOrigin string
}

// Server wraps a BrainGraph and serves the REST API and frontend.
type Server struct {
	graph    *graph.BrainGraph
	mux      *http.ServeMux
	frontend http.Handler
	opts     ServerOptions
}

// NewServer creates a new API server with the given graph.
func NewServer(g *graph.BrainGraph, opts ServerOptions) *Server {
	staticFS, _ := fs.Sub(frontendFiles, "frontend")
	s := &Server{
		graph:    g,
		mux:      http.NewServeMux(),
		frontend: http.FileServer(http.FS(staticFS)),
		opts:     opts,
	}
	s.registerRoutes()
	return s
}

// registerRoutes sets up all routes on the internal mux.
// corsMiddleware is applied once here rather than inside each handler.
func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/api/stats", s.corsMiddleware(s.handleStats))
	s.mux.HandleFunc("/api/nodes", s.corsMiddleware(s.handleNodesAll))
	s.mux.HandleFunc("/api/nodes/", s.corsMiddleware(s.handleNodesOne))
	s.mux.HandleFunc("/api/hubs", s.corsMiddleware(s.handleHubs))
	s.mux.HandleFunc("/api/orphans", s.corsMiddleware(s.handleOrphans))
	s.mux.HandleFunc("/api/search", s.corsMiddleware(s.handleSearch))
	s.mux.HandleFunc("/static/", s.handleStatic)
	s.mux.HandleFunc("/", s.handleFrontend)
}

// Start listens and serves HTTP on the given address.
func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}

func (s *Server) handleFrontend(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// Do NOT rewrite "/" -> "/index.html": http.FileServer redirects any
	// request for "/index.html" back to "/" (Go stdlib special case), which
	// would create an infinite redirect loop. The FileServer already serves
	// index.html for bare directory requests like "/".
	if path != "/" && !strings.Contains(path, ".") {
		// Extensionless routes like /graph -> /graph.html
		if i := strings.IndexByte(path, '?'); i >= 0 {
			path = path[:i]
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = path + ".html"
		s.frontend.ServeHTTP(w, r2)
		return
	}

	s.frontend.ServeHTTP(w, r)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	http.StripPrefix("/static/", s.frontend).ServeHTTP(w, r)
}
