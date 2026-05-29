---
tags: [go, knowledge-graph, second-brain, d3js]
---
# Synapse

Knowledge graph engine for polyglot monorepos. Crawls a repository, extracts
cross-file references from Markdown, C/C++, Rust, and Bazel files, resolves
them to concrete paths, and serves a force-directed graph with a REST API and
embedded web frontend.

![Tag node clustering](docs/Synapse_tags.png)

![Directory clustering](docs/Synapse_folder.png)

## Quickstart

```bash
# Crawl and print stats
go run ./cmd/synapse graph ~/my-repo --stats

# Start the web server (default 127.0.0.1:8080)
go run ./cmd/synapse serve ~/my-repo

# Export the full graph as JSON
go run ./cmd/synapse graph --export /tmp/graph.json ~/my-repo
```

Open `http://localhost:8080` for the dashboard and `http://localhost:8080/graph`
for the interactive graph view.

The server binds to `127.0.0.1` by default and ships no CORS headers, so the
API is only reachable from the local machine and cannot be read by scripts on
other websites you happen to visit. To expose it on the network, set
`--host 0.0.0.0` (and consider `--cors-origin` if you actually need browser
access from another origin).

## What Gets Indexed

| File type | References extracted |
|---|---|
| `.md`, `.markdown` | `[[wiki-links]]`, `[text](path)` links |
| `.c`, `.h`, `.cpp`, `.hpp`, `.cc` | `#include "local/header.h"` |
| `.rs` | `use crate::...`, `mod submodule;` |
| `BUILD`, `BUILD.bazel`, `WORKSPACE`, `.bzl`, `.bazel` | `deps`, `srcs`, `data`, ... attributes |

Markdown files also have their YAML frontmatter `tags` field parsed. Tags are
included in the node data and used for clustering in the graph view.

## Graph View Features

**Filters (sidebar)**
- Text search across node paths
- Minimum degree filter (hide low-connectivity nodes)
- File-type checkboxes (show only `.md` notes, hide build files, etc.)
- Hide orphans toggle (removes degree-0 nodes)

**Tag node clustering**
- Tag nodes appear as gold-outlined circles
- Each note is linked to its tags; the physics simulation pulls tagged notes
  toward their tag node, forming topic clusters
- "Tag nodes" checkbox and "min N" input control visibility threshold

**Directory clustering (tag nodes off)**
- When tag nodes are disabled, the simulation falls back to hierarchical
  directory clustering
- Top-level directories (`apps`, `libs`, `zettelkasten`, ...) are placed in an
  outer ring; their immediate subdirectories (`apps/synapse`, `libs/foo`, ...)
  form smaller rings around their parent
- Each file is pulled toward its deepest matching directory center, so files
  in `apps/synapse/internal/graph/` cluster tightly around `apps/synapse`,
  which in turn clusters around `apps`

**Interaction**
- Click any node for path, file type, tags, in/out edges
- Click any tag node for the tag name and note count
- Drag to reposition, scroll to zoom (0.05x to 10x), click background to close panel

## Project Structure

```
cmd/synapse/          CLI: graph and serve subcommands, export flag
internal/
  graph/              Core data model: BrainGraph, Node, Edge, Stats, Hubs
  extract/            Extractors per file type + frontmatter tag parser
    markdown.go       Wiki-link and MD-link extractor (strips code blocks first)
    c_include.go      C/C++ #include extractor
    rust.go           Rust use/mod extractor
    bazel.go          Bazel label extractor
    frontmatter.go    YAML frontmatter tag parser (no external dependency)
    stripcode.go      Blanks fenced blocks and inline code before regex runs
  crawler/
    walk.go           Recursive file walker with ignore-dir filtering
    crawl.go          Worker-pool crawler: reads files, dispatches extractors
    resolve.go        Resolves RawRefs to concrete file paths
    crawler.go        Config, indexable extensions/names, shouldIndex filter
api/
  server.go           HTTP server, route registration, static file serving
  handlers.go         REST handlers (/api/stats, /api/nodes, /api/hubs, ...)
  frontend/
    index.html        Dashboard (stats, hubs, orphans, search)
    graph.html        Force-directed graph view with D3.js
    app.js            Shared utilities, color maps
    style.css         Dark theme (Tokyo Night)
```

## REST API

| Endpoint | Description |
|---|---|
| `GET /api/stats` | Aggregated statistics: node/edge counts, types, orphans, components |
| `GET /api/nodes` | All nodes with outgoing/incoming edges and tags |
| `GET /api/nodes/{path}` | Single node by relative path |
| `GET /api/hubs?n=20` | Top N nodes by total degree |
| `GET /api/orphans` | Nodes with no edges |
| `GET /api/search?q=term` | Case-insensitive path/name search |

Nodes include a `tags` field (string array, omitted when empty) populated from
YAML frontmatter. Tag data is used by the frontend to create virtual tag nodes
in the simulation; no tag-specific endpoints are needed.

## Install

```bash
# Build a local binary
go build -o synapse ./cmd/synapse

# Run directly without installing
go run ./cmd/synapse serve ~/my-repo
```

## Build and Test

```bash
go build ./...
go test ./...
go vet ./...
```

Requires Go 1.26 or later. No external Go dependencies; D3.js is vendored into the binary.

## Running as a systemd Service

A unit file template is provided in `synapse.service`. Adapt the paths and user before installing:

```bash
# 1. Build the binary
go build -o /usr/local/bin/synapse ./cmd/synapse

# 2. Edit synapse.service: set User, ExecStart path, and the repo root argument

# 3. Install and enable
sudo cp synapse.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now synapse
```

Key fields to adapt in `synapse.service`:

| Field | What to change |
|---|---|
| `User` / `Group` | Your system user |
| `ExecStart` | Path to the compiled binary and your repo root |
| `ReadWritePaths` | Any cache paths the binary needs write access to |

## Configuration

`crawler.Config` fields (used programmatically or via CLI flags):

| Field | Default | Description |
|---|---|---|
| `Root` | required | Repository root directory |
| `Workers` | `runtime.NumCPU()` | Parallel file-reading goroutines |
| `MaxFileSize` | 5 MiB | Files larger than this are skipped |
| `IgnoreDirs` | see below | Directory names to skip entirely |

Default ignored directories: `.git`, `.hg`, `.svn`, `node_modules`, `vendor`,
`target`, `build`, `dist`, `__pycache__`, `.pytest_cache`, `.mypy_cache`,
`bazel-bin`, `bazel-out`, `bazel-testlogs`, `.venv`, `venv`. Additional
dot-prefixed directories (`.obsidian`, `.cache`, etc.) are skipped
automatically by the walker.

Indexable extensions are defined in `crawler/crawler.go` as
`IndexableExtensions` and `IndexableNames`. Edit those sets to add new file
types; add a corresponding `Extractor` implementation in `extract/` and register
it in `extract/extract.go`.

## License

MIT
