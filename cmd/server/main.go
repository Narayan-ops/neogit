package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/yourusername/neogit/internal/analytics"
	"github.com/yourusername/neogit/internal/object"
	"github.com/yourusername/neogit/internal/refs"
)

type Server struct {
	repoPath string
	store    *object.ObjectStore
	ref      *refs.Refs
}

func main() {
	// Get repository path from environment or current directory
	repoPath := os.Getenv("NEOGIT_REPO_PATH")
	if repoPath == "" {
		repoPath = "."
	}

	// Find repository root
	absPath, err := filepath.Abs(repoPath)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	var repoDir string
	for {
		neogitDir := filepath.Join(absPath, ".neogit")
		if _, err := os.Stat(neogitDir); err == nil {
			repoDir = absPath
			break
		}
		parent := filepath.Dir(absPath)
		if parent == absPath {
			fmt.Printf("Error: not a NeoGit repository\n")
			os.Exit(1)
		}
		absPath = parent
	}

	// Initialize server
	neogitDir := filepath.Join(repoDir, ".neogit")
	server := &Server{
		repoPath: repoDir,
		store:    object.NewObjectStore(neogitDir),
		ref:      refs.NewRefs(neogitDir),
	}

	// Setup routes
	http.HandleFunc("/api/commits", server.handleCommits)
	http.HandleFunc("/api/branches", server.handleBranches)
	http.HandleFunc("/api/stats", server.handleStats)
	http.HandleFunc("/api/status", server.handleStatus)

	// Serve static files from web directory
	webDir := filepath.Join(filepath.Dir(repoPath), "web")
	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	port := "8080"
	fmt.Printf("NeoGit server starting on http://localhost:%s\n", port)
	fmt.Printf("Serving repository: %s\n", repoDir)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

type CommitResponse struct {
	Hash      string `json:"hash"`
	Author    string `json:"author"`
	Email     string `json:"email"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
	Parent    string `json:"parent,omitempty"`
}

func (s *Server) handleCommits(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get HEAD commit
	head, err := s.ref.ReadHead()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var currentHash string
	if strings.HasPrefix(head, "ref:") {
		branchName := strings.TrimSpace(strings.TrimPrefix(head, "ref:"))
		currentHash, err = s.ref.ReadRef(branchName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		currentHash = head
	}

	// Walk commit chain
	commits := []CommitResponse{}
	for currentHash != "" {
		data, err := s.store.Read(currentHash)
		if err != nil {
			break
		}

		commit, err := object.DeserializeCommit(data)
		if err != nil {
			break
		}

		commits = append(commits, CommitResponse{
			Hash:      currentHash,
			Author:    commit.Author,
			Email:     commit.Email,
			Message:   commit.Message,
			Timestamp: commit.Time,
			Parent:    commit.Parent,
		})

		currentHash = commit.Parent
	}

	json.NewEncoder(w).Encode(commits)
}

type BranchResponse struct {
	Name string `json:"name"`
	Hash string `json:"hash"`
	Head bool   `json:"head"`
}

func (s *Server) handleBranches(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get current branch
	head, err := s.ref.ReadHead()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var currentBranch string
	if strings.HasPrefix(head, "ref:") {
		currentBranch = strings.TrimSpace(strings.TrimPrefix(head, "ref:"))
	}

	// List branches
	branches, err := s.ref.ListBranches()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := []BranchResponse{}
	for _, branch := range branches {
		hash, _ := s.ref.GetBranch(branch)
		response = append(response, BranchResponse{
			Name: branch,
			Hash: hash,
			Head: branch == filepath.Base(currentBranch),
		})
	}

	json.NewEncoder(w).Encode(response)
}

type StatsResponse struct {
	TotalCommits int         `json:"totalCommits"`
	TotalFiles   int         `json:"totalFiles"`
	FileStats    []FileStats `json:"fileStats"`
}

type FileStats struct {
	Path  string `json:"path"`
	Count int    `json:"count"`
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get HEAD commit
	head, err := s.ref.ReadHead()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var currentHash string
	if strings.HasPrefix(head, "ref:") {
		branchName := strings.TrimSpace(strings.TrimPrefix(head, "ref:"))
		currentHash, err = s.ref.ReadRef(branchName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		currentHash = head
	}

	if currentHash == "" {
		json.NewEncoder(w).Encode(StatsResponse{})
		return
	}

	// Collect statistics
	analytics := analytics.NewAnalytics()
	fileChanges := make(map[string]int)
	commitCount := 0

	for currentHash != "" {
		data, err := s.store.Read(currentHash)
		if err != nil {
			break
		}

		commit, err := object.DeserializeCommit(data)
		if err != nil {
			break
		}

		commitCount++

		treeData, err := s.store.Read(commit.TreeHash)
		if err == nil {
			tree, err := object.DeserializeTree(treeData)
			if err == nil {
				for _, entry := range tree.Entries {
					fileChanges[entry.Name]++
					analytics.UpdateFileStats(entry.Name, 0, 0)
				}
			}
		}

		currentHash = commit.Parent
	}

	mostModified := analytics.GetMostModifiedFiles(10)
	fileStats := []FileStats{}
	for _, fs := range mostModified {
		fileStats = append(fileStats, FileStats{
			Path:  fs.Path,
			Count: fs.ChangeCount,
		})
	}

	response := StatsResponse{
		TotalCommits: commitCount,
		TotalFiles:   len(fileChanges),
		FileStats:    fileStats,
	}

	json.NewEncoder(w).Encode(response)
}

type StatusResponse struct {
	Branch   string   `json:"branch"`
	Staged   []string `json:"staged"`
	Modified []string `json:"modified"`
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get current branch
	head, err := s.ref.ReadHead()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var branch string
	if strings.HasPrefix(head, "ref:") {
		branch = strings.TrimSpace(strings.TrimPrefix(head, "ref:"))
		branch = filepath.Base(branch)
	}

	response := StatusResponse{
		Branch:   branch,
		Staged:   []string{},
		Modified: []string{},
	}

	json.NewEncoder(w).Encode(response)
}
