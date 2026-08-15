# NeoGit

A Git-like Version Control System built from scratch with AI-native features.

## Overview

NeoGit is NOT a wrapper around Git. Every component is built from zero, implementing core Git concepts (objects, DAG, refs, merge) with additional AI-powered features that traditional Git does not have.

## Features

- **Core Git Functionality**: init, add, commit, log, status, branch, checkout, tag, merge, diff
- **Content-Addressable Storage**: SHA-256 based object storage with zlib compression
- **Dual Storage Backends**: Filesystem (default) and SQLite
- **Three-Way Merge**: With conflict detection and resolution
- **Myers Diff Algorithm**: Industry-standard diff implementation
- **AI-Native Features**:
  - AI-generated commit messages (via Ollama)
  - Semantic diff using AST parsing (tree-sitter)
  - AI-powered merge conflict resolution
  - Time machine search across commit history
- **Analytics**: Code churn, hotspots, commit frequency
- **Visual Dashboard**: React-based web interface with D3 commit graph

## Tech Stack

- **Core Engine**: Go 1.21+
- **AI Layer**: Python 3.9+ (FastAPI)
- **Local LLM**: Ollama (mistral, codellama)
- **Visualization**: React + D3.js + Recharts
- **CLI Framework**: Cobra

## Installation

### Prerequisites

1. **Go 1.21+** for the core engine
2. **Python 3.9+** for AI features
3. **Ollama** for local LLM inference
4. **Node.js 18+** for the web dashboard

### Build from Source

```bash
# Clone the repository
git clone <repository-url>
cd neogit

# Install Go dependencies
make deps

# Build for your platform
make dev

# Or build for specific platforms
make build-linux    # Linux binary
make build-windows  # Windows binary
make build-all      # Both platforms
```

The binary will be created in the `dist/` directory (or `neogit` in the current directory for `make dev`).

### Install AI Dependencies

```bash
make ai-deps
```

### Install Web Dashboard Dependencies

```bash
make web-deps
```

## Quick Start

### Initialize a Repository

```bash
neogit init
```

This creates the `.neogit` directory structure:
- `.neogit/objects/` - Content-addressable object storage
- `.neogit/refs/` - Branch and tag references
- `.neogit/HEAD` - Current branch reference
- `.neogit/index` - Staging area
- `.neogit/config` - Repository configuration

### Add Files

```bash
neogit add <file>
neogit add .  # Add all files
```

### Commit Changes

```bash
# Manual commit message
neogit commit -m "feat: add login feature"

# AI-generated commit message
neogit commit --ai
```

### View History

```bash
neogit log
neogit log --graph  # With ASCII graph
```

### Branching

```bash
# Create branch
neogit branch feature-x

# Switch branch
neogit checkout feature-x

# List branches
neogit branch
```

### Merging

```bash
# Standard merge
neogit merge feature-x

# AI-assisted merge conflict resolution
neogit merge feature-x --ai
```

### View Status

```bash
neogit status
```

### Analytics

```bash
neogit stats
```

### Semantic Diff

```bash
neogit diff --semantic
```

### Time Machine Search

```bash
neogit when "login function"
```

## AI Features Setup

### Start Ollama

```bash
# Install Ollama first (https://ollama.ai)
ollama serve

# Pull required models
ollama pull mistral
ollama pull codellama
```

### Start AI Service

```bash
make ai-start
# or manually:
cd ai && uvicorn main:app --port 7700 --reload
```

The AI service runs on `http://localhost:7700`.

### AI Endpoints

- `POST /commit-message` - Generate commit messages
- `POST /semantic-diff` - AST-based semantic diff
- `POST /resolve` - AI merge conflict resolution
- `POST /when` - Time machine search

## Web Dashboard

### Start the Dashboard

```bash
make web-start
# or manually:
cd web && npm run dev
```

The dashboard will be available at `http://localhost:3000`.

### Dashboard Features

- **Commit Graph**: D3-based visualization of the commit DAG
- **Branch View**: List all branches with status
- **Analytics**: Charts for commit frequency, code churn, hotspots

## Storage Backends

### Filesystem Backend (Default)

Objects are stored in `.neogit/objects/` using the Git-style layout:
- First 2 characters of hash = directory name
- Remaining characters = filename
- Content is zlib-compressed

Example: `a948904f2f0f479b...` → `.neogit/objects/a9/48904f2f0f479b...`

### SQLite Backend

Initialize with SQLite backend:

```bash
neogit init --backend sqlite
```

Or change backend in `.neogit/config`:

```
backend=sqlite
```

SQLite stores all objects in a single `objects.db` file with the schema:

```sql
CREATE TABLE objects (
    hash TEXT PRIMARY KEY,
    type TEXT NOT NULL,
    data BLOB NOT NULL,
    size INTEGER NOT NULL,
    created INTEGER NOT NULL
);
```

## Architecture

### Core Components

- **Object Store**: Content-addressable storage (blob, tree, commit)
- **Index**: Staging area management
- **Refs**: Branch and tag references
- **Graph**: DAG traversal (BFS, DFS, topological sort, LCA)
- **Diff**: Myers diff algorithm
- **Merge**: Three-way merge with conflict detection
- **Backend**: Pluggable storage interface
- **Analytics**: Repository statistics
- **Config**: Repository and global configuration

### Directory Structure

```
neogit/
├── cmd/
│   └── neogit/
│       └── main.go              CLI entrypoint
├── internal/
│   ├── object/                  Object types and storage
│   ├── index/                   Staging area
│   ├── refs/                    References
│   ├── graph/                   DAG operations
│   ├── diff/                    Myers diff
│   ├── merge/                   Three-way merge
│   ├── backend/                 Storage backends
│   ├── analytics/               Statistics
│   └── config/                  Configuration
├── ai/                          Python AI service
│   ├── main.py                  FastAPI app
│   ├── commit_message.py
│   ├── semantic_diff.py
│   ├── merge_resolver.py
│   ├── time_machine.py
│   └── requirements.txt
├── web/                         React dashboard
│   ├── src/
│   │   ├── components/
│   │   └── App.jsx
│   └── package.json
├── tests/
│   ├── integration/
│   └── unit/
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Development

### Running Tests

```bash
make test
```

### Code Formatting

```bash
make fmt
```

### Linting

```bash
make lint
```

### Cross-Platform Build

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o neogit ./cmd/neogit

# Windows
GOOS=windows GOARCH=amd64 go build -o neogit.exe ./cmd/neogit
```

## Implementation Phases

The project is organized into implementation phases:

1. **Phase 1 (Weeks 1-4)**: Core Engine - init, add, commit, log, status
2. **Phase 2 (Weeks 5-8)**: Branching and References - branch, checkout, tag
3. **Phase 3 (Weeks 9-12)**: Diff and Merge - diff, merge with three-way algorithm
4. **Phase 4 (Weeks 13-16)**: Analytics and SQLite Backend - stats, SQLite storage
5. **Phase 5 (Weeks 17-20)**: AI Layer - commit messages, semantic diff, merge resolution, time machine
6. **Phase 6 (Weeks 21-24)**: React Dashboard - visualization and analytics UI

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changesfollowing the implementation phases
4. Write tests for new functionality
5. Submit a pull request

## License

MIT License - See LICENSE file for details

## Acknowledgments

- Git for the original design inspiration
- Myers diff algorithm (Eugene Myers)
- Ollama for local LLM runtime
- Cobra for CLI framework
- tree-sitter for AST parsing
