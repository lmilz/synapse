package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"codeberg.org/lmilz/synapse/internal/graph"
)

// writeJSON encodes data as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// corsMiddleware adds CORS headers and handles preflight OPTIONS requests.
// Apply once at route registration, not inline per handler. When the configured
// allow-origin is empty (default), no CORS headers are sent — browsers will
// block cross-origin scripts from reading the local API.
func (s *Server) corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	origin := s.opts.AllowOrigin
	return func(w http.ResponseWriter, r *http.Request) {
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if origin != "*" {
				w.Header().Add("Vary", "Origin")
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

// handleStats returns aggregated graph statistics.
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, s.graph.Stats())
}

// handleNodesAll returns all nodes, or delegates to search when ?q= is set.
func (s *Server) handleNodesAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if r.URL.Query().Get("q") != "" {
		s.handleSearch(w, r)
		return
	}
	writeJSON(w, http.StatusOK, s.graph.Nodes())
}

// handleNodesOne returns a single node by path (GET /api/nodes/{path}).
func (s *Server) handleNodesOne(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/nodes/")
	if path == "" {
		writeError(w, http.StatusBadRequest, "missing node path")
		return
	}
	node, ok := s.graph.Node(path)
	if !ok {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	writeJSON(w, http.StatusOK, node)
}

// handleHubs returns the top N hub nodes (most connected).
func (s *Server) handleHubs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	n := 20
	if nStr := r.URL.Query().Get("n"); nStr != "" {
		if parsed, err := strconv.Atoi(nStr); err == nil && parsed > 0 {
			n = parsed
		}
	}
	writeJSON(w, http.StatusOK, s.graph.Hubs(n))
}

// handleOrphans returns nodes with no edges.
func (s *Server) handleOrphans(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, s.graph.Orphans())
}

// handleSearch searches nodes by path/name (case-insensitive substring match).
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	q := r.URL.Query().Get("q")
	if q == "" {
		writeError(w, http.StatusBadRequest, "missing query parameter 'q'")
		return
	}
	qlower := strings.ToLower(q)
	var results []*graph.Node
	for _, node := range s.graph.Nodes() {
		if strings.Contains(strings.ToLower(node.Path), qlower) ||
			strings.Contains(strings.ToLower(node.Name()), qlower) {
			results = append(results, node)
		}
	}
	writeJSON(w, http.StatusOK, results)
}
