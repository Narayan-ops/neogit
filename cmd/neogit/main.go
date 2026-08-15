package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/yourusername/neogit/internal/analytics"
	"github.com/yourusername/neogit/internal/config"
	"github.com/yourusername/neogit/internal/diff"
	"github.com/yourusername/neogit/internal/graph"
	"github.com/yourusername/neogit/internal/index"
	"github.com/yourusername/neogit/internal/merge"
	"github.com/yourusername/neogit/internal/object"
	"github.com/yourusername/neogit/internal/refs"
)

var rootCmd = &cobra.Command{
	Use:   "neogit",
	Short: "A Git-like Version Control System from scratch",
	Long: `NeoGit is a Git-like Version Control System built from zero.
It implements core Git concepts (objects, DAG, refs, merge) with AI-native features.`,
}

var (
	repoPath string
	verbose  bool
	backend  string
	initPath string
)

func init() {
	rootCmd.PersistentFlags().StringVarP(&repoPath, "repo", "r", ".", "Repository path")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	initCmd.Flags().StringVar(&backend, "backend", "filesystem", "Storage backend (filesystem or sqlite)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// initCmd initializes a new repository
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new NeoGit repository",
	Long:  "Create a new NeoGit repository in the current directory or specified path.",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}
		return runInit(path, backend)
	},
}

func runInit(path string, backend string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	fmt.Printf("Initializing NeoGit repository in %s\n", absPath)

	// Create .neogit directory structure
	neogitDir := filepath.Join(absPath, ".neogit")
	dirs := []string{
		neogitDir,
		filepath.Join(neogitDir, "objects"),
		filepath.Join(neogitDir, "refs"),
		filepath.Join(neogitDir, "refs", "heads"),
		filepath.Join(neogitDir, "refs", "tags"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
		if verbose {
			fmt.Printf("Created: %s\n", dir)
		}
	}

	// Create HEAD file
	headFile := filepath.Join(neogitDir, "HEAD")
	if err := os.WriteFile(headFile, []byte("ref: refs/heads/main"), 0644); err != nil {
		return fmt.Errorf("failed to create HEAD: %w", err)
	}
	if verbose {
		fmt.Printf("Created: %s\n", headFile)
	}

	// Create empty index file
	indexFile := filepath.Join(neogitDir, "index")
	if err := os.WriteFile(indexFile, []byte{}, 0644); err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}
	if verbose {
		fmt.Printf("Created: %s\n", indexFile)
	}

	// Create config file
	configFile := filepath.Join(neogitDir, "config")
	cfg := &config.Config{
		Backend:  backend,
		RepoPath: absPath,
	}
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to create config: %w", err)
	}
	if verbose {
		fmt.Printf("Created: %s\n", configFile)
	}

	fmt.Println("NeoGit repository initialized successfully!")
	return nil
}

// addCmd adds files to the staging area
var addCmd = &cobra.Command{
	Use:   "add <file>...",
	Short: "Add files to the staging area",
	Long:  "Add one or more files to the staging area (index).",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAdd(args)
	},
}

func runAdd(files []string) error {
	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize object store
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	store := object.NewObjectStore(neogitDir)

	// Load index
	idx, err := index.LoadIndex(filepath.Join(neogitDir, "index"))
	if err != nil {
		return fmt.Errorf("failed to load index: %w", err)
	}

	// Process each file
	for _, file := range files {
		absPath, err := filepath.Abs(file)
		if err != nil {
			return fmt.Errorf("failed to get absolute path for %s: %w", file, err)
		}

		// Check if file exists
		info, err := os.Stat(absPath)
		if err != nil {
			return fmt.Errorf("failed to stat %s: %w", file, err)
		}

		if info.IsDir() {
			// Skip directories for now
			continue
		}

		// Read file content
		content, err := ioutil.ReadFile(absPath)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", file, err)
		}

		// Create blob object
		blob := &object.Blob{Content: content}
		serialized, err := blob.Serialize()
		if err != nil {
			return fmt.Errorf("failed to serialize blob: %w", err)
		}

		// Write to object store
		hash, err := store.Write(serialized)
		if err != nil {
			return fmt.Errorf("failed to write object: %w", err)
		}

		// Get file mode
		mode := "100644" // Default regular file mode
		if info.Mode()&0111 != 0 {
			mode = "100755" // Executable
		}

		// Get relative path from repo root
		relPath, err := filepath.Rel(cfg.RepoPath, absPath)
		if err != nil {
			return fmt.Errorf("failed to get relative path: %w", err)
		}

		// Update index
		idx.Add(relPath, hash, mode)

		if verbose {
			fmt.Printf("Added: %s (hash: %s)\n", relPath, hash[:7])
		}
	}

	// Save index
	if err := idx.Save(filepath.Join(neogitDir, "index")); err != nil {
		return fmt.Errorf("failed to save index: %w", err)
	}

	fmt.Printf("Added %d file(s) to staging area\n", len(files))
	return nil
}

func findRepoDir() (string, error) {
	path := repoPath
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Walk up to find .neogit directory
	for {
		neogitDir := filepath.Join(absPath, ".neogit")
		if _, err := os.Stat(neogitDir); err == nil {
			return absPath, nil
		}

		parent := filepath.Dir(absPath)
		if parent == absPath {
			return "", fmt.Errorf("not a NeoGit repository (or any parent up to %s)", path)
		}
		absPath = parent
	}
}

// commitCmd creates a new commit
var commitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Create a new commit",
	Long:  "Create a new commit from the staged changes.",
	RunE: func(cmd *cobra.Command, args []string) error {
		message, _ := cmd.Flags().GetString("message")
		useAI, _ := cmd.Flags().GetBool("ai")
		return runCommit(message, useAI)
	},
}

func runCommit(message string, useAI bool) error {
	if message == "" && !useAI {
		return fmt.Errorf("commit message required (use -m flag or --ai)")
	}

	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize object store
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	store := object.NewObjectStore(neogitDir)

	// Load index
	idx, err := index.LoadIndex(filepath.Join(neogitDir, "index"))
	if err != nil {
		return fmt.Errorf("failed to load index: %w", err)
	}

	if len(idx.Entries) == 0 {
		return fmt.Errorf("nothing to commit (index is empty)")
	}

	// Generate AI commit message if requested
	if useAI && message == "" {
		aiMessage, err := generateAICommitMessage(idx, store)
		if err != nil {
			fmt.Printf("Warning: AI message generation failed: %v\n", err)
			fmt.Println("Using default message")
			message = "Auto-generated commit"
		} else {
			message = aiMessage
			fmt.Printf("AI generated message: %s\n", message)
		}
	}

	// Build tree from index
	rootTreeHash, err := buildTreeFromIndex(idx, store)
	if err != nil {
		return fmt.Errorf("failed to build tree: %w", err)
	}

	// Get parent commit
	ref := refs.NewRefs(neogitDir)
	head, err := ref.ReadHead()
	if err != nil {
		return fmt.Errorf("failed to read HEAD: %w", err)
	}

	var parentHash string
	// If head is a branch name, read the branch ref
	if head != "" && len(head) < 64 {
		// It's a branch name
		parentHash, err = ref.ReadRef("refs/heads/" + head)
		if err != nil {
			if err.Error() == "ref not found" {
				// First commit - no parent
				parentHash = ""
			} else {
				return fmt.Errorf("failed to read branch ref: %w", err)
			}
		}
	} else {
		// It's a commit hash (detached HEAD) or empty
		parentHash = head
	}

	// Get author info
	currentUser, err := user.Current()
	if err != nil {
		return fmt.Errorf("failed to get current user: %w", err)
	}
	author := cfg.Author
	if author == "" {
		author = currentUser.Username
	}
	email := cfg.Email
	if email == "" {
		email = currentUser.Username + "@localhost"
	}

	// Create commit object
	commit := object.NewCommit(rootTreeHash, parentHash, author, email, message)
	serialized, err := commit.Serialize()
	if err != nil {
		return fmt.Errorf("failed to serialize commit: %w", err)
	}

	// Write commit to object store
	commitHash, err := store.Write(serialized)
	if err != nil {
		return fmt.Errorf("failed to write commit: %w", err)
	}

	// Update branch ref - NEVER touch HEAD
	if head != "" && len(head) < 64 {
		// It's a branch name - update the branch ref
		if err := ref.WriteRef("refs/heads/"+head, commitHash); err != nil {
			return fmt.Errorf("failed to update branch ref: %w", err)
		}
		if verbose {
			fmt.Printf("Updated branch %s to %s\n", head, commitHash[:7])
		}
	}
	// If HEAD is detached (commit hash), don't update any ref

	// Clear index
	idx.Clear()
	if err := idx.Save(filepath.Join(neogitDir, "index")); err != nil {
		return fmt.Errorf("failed to clear index: %w", err)
	}

	fmt.Printf("[%s %s] %s\n", author, commitHash[:7], message)
	return nil
}

type AICommitRequest struct {
	Diff string `json:"diff"`
}

type AICommitResponse struct {
	Message string `json:"message"`
}

type SemanticDiffRequest struct {
	OldSource string `json:"old_source"`
	NewSource string `json:"new_source"`
	Language  string `json:"language"`
}

type SemanticDiffResponse struct {
	Summary string `json:"summary"`
}

func detectLanguage(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".js":
		return "javascript"
	case ".go":
		return "go"
	case ".py":
		return "python"
	case ".ts":
		return "typescript"
	case ".java":
		return "java"
	case ".c", ".cpp", ".h", ".hpp":
		return "c"
	case ".rs":
		return "rust"
	default:
		return "text"
	}
}

func getSemanticDiff(oldContent, newContent, lang string) (string, error) {
	reqBody := SemanticDiffRequest{
		OldSource: oldContent,
		NewSource: newContent,
		Language:  lang,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post("http://localhost:7700/semantic-diff", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var aiResp SemanticDiffResponse
	if err := json.NewDecoder(resp.Body).Decode(&aiResp); err != nil {
		return "", err
	}

	return aiResp.Summary, nil
}

func generateAICommitMessage(idx *index.Index, store *object.ObjectStore) (string, error) {
	// Build diff from staged files
	var diffBuilder strings.Builder
	for _, entry := range idx.Entries {
		// Read blob content
		data, err := store.Read(entry.Hash)
		if err != nil {
			continue
		}
		blob, err := object.DeserializeBlob(data)
		if err != nil {
			continue
		}
		diffBuilder.WriteString(fmt.Sprintf("File: %s\n", entry.Path))
		diffBuilder.WriteString(string(blob.Content))
		diffBuilder.WriteString("\n---\n")
	}

	// Call AI service
	reqBody := AICommitRequest{Diff: diffBuilder.String()}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post("http://localhost:7700/commit-message", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var aiResp AICommitResponse
	if err := json.NewDecoder(resp.Body).Decode(&aiResp); err != nil {
		return "", err
	}

	return aiResp.Message, nil
}

func buildTreeFromIndex(idx *index.Index, store *object.ObjectStore) (string, error) {
	// Group entries by directory
	groups := idx.GroupByDirectory()

	// Sort directories depth-first
	dirs := make([]string, 0, len(groups))
	for dir := range groups {
		dirs = append(dirs, dir)
	}
	sort.Slice(dirs, func(i, j int) bool {
		return countDepth(dirs[i]) > countDepth(dirs[j])
	})

	// Build trees bottom-up
	treeHashes := make(map[string]string)

	for _, dir := range dirs {
		entries := groups[dir]
		tree := &object.Tree{}

		for _, entry := range entries {
			// Check if entry is a directory (has a tree hash)
			if childHash, exists := treeHashes[entry.Path]; exists {
				tree.AddEntry("040000", filepath.Base(entry.Path), childHash)
			} else {
				tree.AddEntry(entry.Mode, filepath.Base(entry.Path), entry.Hash)
			}
		}

		serialized, err := tree.Serialize()
		if err != nil {
			return "", fmt.Errorf("failed to serialize tree: %w", err)
		}

		hash, err := store.Write(serialized)
		if err != nil {
			return "", fmt.Errorf("failed to write tree: %w", err)
		}

		treeHashes[dir] = hash
	}

	// Return root tree hash (empty string = root)
	if rootHash, exists := treeHashes[""]; exists {
		return rootHash, nil
	}

	// If no root tree was created, return the first one
	for _, hash := range treeHashes {
		return hash, nil
	}

	return "", fmt.Errorf("no tree created")
}

func countDepth(path string) int {
	return strings.Count(path, string(filepath.Separator))
}

// logCmd shows commit history
var logCmd = &cobra.Command{
	Use:   "log",
	Short: "Show commit history",
	Long:  "Display the commit history starting from HEAD.",
	RunE: func(cmd *cobra.Command, args []string) error {
		showGraph, _ := cmd.Flags().GetBool("graph")
		return runLog(showGraph)
	},
}

func runLog(showGraph bool) error {
	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize object store
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	store := object.NewObjectStore(neogitDir)

	// Get HEAD commit
	ref := refs.NewRefs(neogitDir)
	head, err := ref.ReadHead()
	if err != nil {
		return fmt.Errorf("failed to read HEAD: %w", err)
	}

	var currentHash string
	// If head is a branch name, read the branch ref
	if head != "" && !strings.Contains(head, "ref:") && len(head) < 64 {
		currentHash, err = ref.ReadRef("refs/heads/" + head)
		if err != nil {
			if err.Error() == "ref not found" {
				fmt.Println("No commits yet")
				return nil
			}
			return fmt.Errorf("failed to read branch ref: %w", err)
		}
		if verbose {
			fmt.Printf("Showing log for branch: %s\n", head)
		}
	} else {
		currentHash = head
		if verbose {
			fmt.Println("Showing log for detached HEAD")
		}
	}

	if currentHash == "" {
		fmt.Println("No commits yet")
		return nil
	}

	// Walk commit chain
	commitCount := 0
	for currentHash != "" {
		// Read commit object
		data, err := store.Read(currentHash)
		if err != nil {
			return fmt.Errorf("failed to read commit %s: %w", currentHash, err)
		}

		commit, err := object.DeserializeCommit(data)
		if err != nil {
			return fmt.Errorf("failed to deserialize commit: %w", err)
		}

		// Print commit info
		timestamp := time.Unix(commit.Time, 0).Format("2006-01-02 15:04:05")
		fmt.Printf("commit %s\n", currentHash)
		fmt.Printf("Author: %s <%s>\n", commit.Author, commit.Email)
		fmt.Printf("Date:   %s\n", timestamp)
		fmt.Printf("\n    %s\n\n", commit.Message)

		commitCount++

		// Move to parent
		currentHash = commit.Parent
	}

	if verbose {
		fmt.Printf("Total commits: %d\n", commitCount)
	}

	return nil
}

// statusCmd shows repository status
var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show repository status",
	Long:  "Display the status of the working directory and staging area.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runStatus()
	},
}

func runStatus() error {
	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize object store
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	store := object.NewObjectStore(neogitDir)

	// Load index
	idx, err := index.LoadIndex(filepath.Join(neogitDir, "index"))
	if err != nil {
		return fmt.Errorf("failed to load index: %w", err)
	}

	// Get current branch
	ref := refs.NewRefs(neogitDir)
	head, err := ref.ReadHead()
	if err != nil {
		return fmt.Errorf("failed to read HEAD: %w", err)
	}

	var currentBranch string
	if strings.HasPrefix(head, "ref:") {
		currentBranch = strings.TrimSpace(strings.TrimPrefix(head, "ref:"))
		fmt.Printf("On branch %s\n", filepath.Base(currentBranch))
	} else if head != "" {
		if len(head) >= 7 {
			fmt.Printf("HEAD detached at %s\n", head[:7])
		} else {
			fmt.Printf("HEAD detached at %s\n", head)
		}
	} else {
		fmt.Println("HEAD not set")
	}

	// Get HEAD commit tree
	var headTreeHash string
	// Get commit hash from HEAD
	var commitHash string
	if head != "" && len(head) < 64 {
		// It's a branch name
		commitHash, err = ref.ReadRef("refs/heads/" + head)
		if err != nil {
			commitHash = ""
		}
	} else if head != "" {
		// It's a commit hash (detached HEAD)
		commitHash = head
	}

	// Get tree from commit
	if commitHash != "" {
		data, err := store.Read(commitHash)
		if err == nil {
			commit, err := object.DeserializeCommit(data)
			if err == nil {
				headTreeHash = commit.TreeHash
			}
		}
	}

	// Check for staged changes
	stagedCount := len(idx.Entries)
	if stagedCount > 0 {
		fmt.Println("\nChanges to be committed:")
		fmt.Println("  (use \"neogit commit -m <message>\" to commit)")
		for _, entry := range idx.Entries {
			fmt.Printf("\tnew file:   %s\n", entry.Path)
		}
	}

	// Check for unstaged changes
	unstaged := []string{}
	if headTreeHash != "" {
		// Get HEAD tree
		treeData, err := store.Read(headTreeHash)
		if err == nil {
			tree, err := object.DeserializeTree(treeData)
			if err == nil {
				// Build map of tracked files
				trackedFiles := make(map[string]string)
				for _, entry := range tree.Entries {
					trackedFiles[entry.Name] = entry.Hash
				}

				// Check working directory
				filepath.Walk(cfg.RepoPath, func(path string, info os.FileInfo, err error) error {
					if err != nil {
						return nil
					}

					// Skip .neogit directory
					if strings.Contains(path, ".neogit") {
						return nil
					}

					relPath, err := filepath.Rel(cfg.RepoPath, path)
					if err != nil {
						return nil
					}

					if info.IsDir() {
						return nil
					}

					// Check if file is tracked
					if trackedHash, exists := trackedFiles[relPath]; exists {
						// Check if modified
						content, err := ioutil.ReadFile(path)
						if err != nil {
							return nil
						}

						blob := &object.Blob{Content: content}
						serialized, err := blob.Serialize()
						if err != nil {
							return nil
						}

						currentHash := sha256Hash(serialized)
						if currentHash != trackedHash {
							unstaged = append(unstaged, relPath)
						}
					}
					return nil
				})
			}
		}
	}

	if len(unstaged) > 0 {
		fmt.Println("\nChanges not staged for commit:")
		fmt.Println("  (use \"neogit add <file>...\" to update what will be committed)")
		for _, path := range unstaged {
			fmt.Printf("\tmodified: %s\n", path)
		}
	}

	if stagedCount == 0 && len(unstaged) == 0 {
		fmt.Println("\nnothing to commit, working tree clean")
	}

	return nil
}

func sha256Hash(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}

// branchCmd manages branches
var branchCmd = &cobra.Command{
	Use:   "branch",
	Short: "Manage branches",
	Long:  "List, create, or delete branches.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return runListBranches()
		}
		return runCreateBranch(args[0])
	},
}

func runListBranches() error {
	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize refs
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	ref := refs.NewRefs(neogitDir)

	// Get current branch
	head, err := ref.ReadHead()
	if err != nil {
		return fmt.Errorf("failed to read HEAD: %w", err)
	}

	var currentBranch string
	if strings.HasPrefix(head, "ref:") {
		currentBranch = strings.TrimSpace(strings.TrimPrefix(head, "ref:"))
	}

	// List branches
	branches, err := ref.ListBranches()
	if err != nil {
		return fmt.Errorf("failed to list branches: %w", err)
	}

	if len(branches) == 0 {
		fmt.Println("No branches yet")
		return nil
	}

	for _, branch := range branches {
		if branch == filepath.Base(currentBranch) {
			fmt.Printf("* %s\n", branch)
		} else {
			fmt.Printf("  %s\n", branch)
		}
	}

	return nil
}

func runCreateBranch(name string) error {
	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize refs
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	ref := refs.NewRefs(neogitDir)

	// Get current commit hash
	head, err := ref.ReadHead()
	if err != nil {
		return fmt.Errorf("failed to read HEAD: %w", err)
	}

	var commitHash string
	// If head is a branch name, read the branch ref
	if head != "" && !strings.Contains(head, "ref:") && len(head) < 64 {
		commitHash, err = ref.ReadRef("refs/heads/" + head)
		if err != nil {
			if err.Error() == "ref not found" {
				return fmt.Errorf("no commits yet, cannot create branch")
			}
			return fmt.Errorf("failed to read branch ref: %w", err)
		}
	} else {
		commitHash = head
	}

	if commitHash == "" {
		return fmt.Errorf("no commits yet, cannot create branch")
	}

	// Create branch
	if err := ref.CreateBranch(name, commitHash); err != nil {
		return fmt.Errorf("failed to create branch: %w", err)
	}

	fmt.Printf("Created branch %s at %s\n", name, commitHash[:7])
	return nil
}

// checkoutCmd switches branches or restores files
var checkoutCmd = &cobra.Command{
	Use:   "checkout <branch|commit>",
	Short: "Switch branches or restore files",
	Long:  "Switch to a different branch or restore working tree files.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runCheckout(args[0])
	},
}

func runCheckout(target string) error {
	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize object store and refs
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	store := object.NewObjectStore(neogitDir)
	ref := refs.NewRefs(neogitDir)

	// Resolve target to commit hash
	var commitHash string
	var isBranch bool

	// Try as branch first
	branchHash, err := ref.GetBranch(target)
	if err == nil && branchHash != "" {
		commitHash = branchHash
		isBranch = true
	} else {
		// Try as commit hash
		if store.Exists(target) {
			commitHash = target
			isBranch = false
		} else {
			return fmt.Errorf("%s is not a valid branch or commit", target)
		}
	}

	// Read commit
	data, err := store.Read(commitHash)
	if err != nil {
		return fmt.Errorf("failed to read commit: %w", err)
	}

	commit, err := object.DeserializeCommit(data)
	if err != nil {
		return fmt.Errorf("failed to deserialize commit: %w", err)
	}

	if verbose {
		fmt.Printf("Commit: %s\n", commit.Message)
		if commit.Parent != "" {
			fmt.Printf("Parent: %s\n", commit.Parent[:7])
		}
	}

	// Update HEAD - write symbolic ref for branch
	if isBranch {
		if err := ref.WriteHead("ref: refs/heads/" + target); err != nil {
			return fmt.Errorf("failed to update HEAD: %w", err)
		}
		fmt.Printf("Switched to branch '%s'\n", target)
	} else {
		// Detached HEAD - write commit hash directly
		if err := ref.WriteHead(commitHash); err != nil {
			return fmt.Errorf("failed to update HEAD: %w", err)
		}
		fmt.Printf("HEAD is now at %s\n", commitHash[:7])
	}

	// Expand tree to working directory
	if err := expandTreeToWorkingDirectory(commit.TreeHash, store, cfg.RepoPath); err != nil {
		return fmt.Errorf("failed to expand tree: %w", err)
	}

	// Update index to match the new tree
	idx, err := index.LoadIndex(filepath.Join(neogitDir, "index"))
	if err != nil {
		return fmt.Errorf("failed to load index: %w", err)
	}
	idx.Clear()

	// Add all files from tree to index
	if err := addTreeToIndex(commit.TreeHash, "", store, idx); err != nil {
		return fmt.Errorf("failed to update index: %w", err)
	}

	if err := idx.Save(filepath.Join(neogitDir, "index")); err != nil {
		return fmt.Errorf("failed to save index: %w", err)
	}

	if verbose {
		fmt.Println("Working tree updated")
	}

	return nil
}

func expandTreeToWorkingDirectory(treeHash string, store *object.ObjectStore, basePath string) error {
	// Read tree
	treeData, err := store.Read(treeHash)
	if err != nil {
		return err
	}

	tree, err := object.DeserializeTree(treeData)
	if err != nil {
		return err
	}

	// Process each entry
	for _, entry := range tree.Entries {
		entryPath := filepath.Join(basePath, entry.Name)

		if entry.Mode == "040000" {
			// Directory - recurse
			if err := os.MkdirAll(entryPath, 0755); err != nil {
				return err
			}
			if err := expandTreeToWorkingDirectory(entry.Hash, store, entryPath); err != nil {
				return err
			}
		} else {
			// File - read blob and write to disk
			blobData, err := store.Read(entry.Hash)
			if err != nil {
				return err
			}

			blob, err := object.DeserializeBlob(blobData)
			if err != nil {
				return err
			}

			if err := os.WriteFile(entryPath, blob.Content, 0644); err != nil {
				return err
			}
		}
	}

	return nil
}

func addTreeToIndex(treeHash, basePath string, store *object.ObjectStore, idx *index.Index) error {
	// Read tree
	treeData, err := store.Read(treeHash)
	if err != nil {
		return err
	}

	tree, err := object.DeserializeTree(treeData)
	if err != nil {
		return err
	}

	// Process each entry
	for _, entry := range tree.Entries {
		fullPath := filepath.Join(basePath, entry.Name)

		if entry.Mode == "040000" {
			// Directory - recurse
			if err := addTreeToIndex(entry.Hash, fullPath, store, idx); err != nil {
				return err
			}
		} else {
			// File - add to index
			idx.Add(fullPath, entry.Hash, entry.Mode)
		}
	}

	return nil
}

func mergeTrees(ancestorTree, ourTree, theirTree string, store *object.ObjectStore, basePath string) (string, []string, error) {
	// Read all three trees
	ancestorData, err := store.Read(ancestorTree)
	if err != nil {
		return "", nil, err
	}
	ancestor, err := object.DeserializeTree(ancestorData)
	if err != nil {
		return "", nil, err
	}

	ourData, err := store.Read(ourTree)
	if err != nil {
		return "", nil, err
	}
	ours, err := object.DeserializeTree(ourData)
	if err != nil {
		return "", nil, err
	}

	theirData, err := store.Read(theirTree)
	if err != nil {
		return "", nil, err
	}
	theirs, err := object.DeserializeTree(theirData)
	if err != nil {
		return "", nil, err
	}

	// Build maps of file entries
	ancestorFiles := make(map[string]string)
	for _, entry := range ancestor.Entries {
		ancestorFiles[entry.Name] = entry.Hash
	}

	ourFiles := make(map[string]string)
	for _, entry := range ours.Entries {
		ourFiles[entry.Name] = entry.Hash
	}

	theirFiles := make(map[string]string)
	for _, entry := range theirs.Entries {
		theirFiles[entry.Name] = entry.Hash
	}

	// Collect all unique files
	allFiles := make(map[string]bool)
	for file := range ancestorFiles {
		allFiles[file] = true
	}
	for file := range ourFiles {
		allFiles[file] = true
	}
	for file := range theirFiles {
		allFiles[file] = true
	}

	// Create merged tree
	mergedTree := &object.Tree{}
	conflicts := []string{}

	for file := range allFiles {
		ancestorHash := ancestorFiles[file]
		ourHash := ourFiles[file]
		theirHash := theirFiles[file]

		// Case 1: File unchanged in both branches
		if ourHash == theirHash {
			if ourHash != "" {
				// Use the common version
				blobData, err := store.Read(ourHash)
				if err != nil {
					continue
				}
				blob, err := object.DeserializeBlob(blobData)
				if err != nil {
					continue
				}
				newBlob := &object.Blob{Content: blob.Content}
				serialized, err := newBlob.Serialize()
				if err != nil {
					continue
				}
				newHash, err := store.Write(serialized)
				if err != nil {
					continue
				}
				mergedTree.AddEntry("100644", file, newHash)
			}
			continue
		}

		// Case 2: File changed in only one branch
		if ourHash == ancestorHash && theirHash != ancestorHash {
			// Only they changed - use their version
			blobData, err := store.Read(theirHash)
			if err != nil {
				continue
			}
			blob, err := object.DeserializeBlob(blobData)
			if err != nil {
				continue
			}
			newBlob := &object.Blob{Content: blob.Content}
			serialized, err := newBlob.Serialize()
			if err != nil {
				continue
			}
			newHash, err := store.Write(serialized)
			if err != nil {
				continue
			}
			mergedTree.AddEntry("100644", file, newHash)
			continue
		}

		if theirHash == ancestorHash && ourHash != ancestorHash {
			// Only we changed - use our version
			blobData, err := store.Read(ourHash)
			if err != nil {
				continue
			}
			blob, err := object.DeserializeBlob(blobData)
			if err != nil {
				continue
			}
			newBlob := &object.Blob{Content: blob.Content}
			serialized, err := newBlob.Serialize()
			if err != nil {
				continue
			}
			newHash, err := store.Write(serialized)
			if err != nil {
				continue
			}
			mergedTree.AddEntry("100644", file, newHash)
			continue
		}

		// Case 3: Both changed - need three-way merge
		if ourHash != "" && theirHash != "" && ancestorHash != "" {
			ancestorContent := readFileContent(store, ancestorHash)
			ourContent := readFileContent(store, ourHash)
			theirContent := readFileContent(store, theirHash)

			ancestorLines := strings.Split(ancestorContent, "\n")
			ourLines := strings.Split(ourContent, "\n")
			theirLines := strings.Split(theirContent, "\n")

			// Use three-way merge from internal/merge package
			result := merge.ThreeWayMerge(ancestorLines, ourLines, theirLines)

			if result.HasConflict {
				conflicts = append(conflicts, file)
				// Write conflicted content with markers
				newBlob := &object.Blob{Content: []byte(result.Content)}
				serialized, err := newBlob.Serialize()
				if err != nil {
					continue
				}
				newHash, err := store.Write(serialized)
				if err != nil {
					continue
				}
				mergedTree.AddEntry("100644", file, newHash)
			} else {
				// Clean merge - write merged content
				newBlob := &object.Blob{Content: []byte(result.Content)}
				serialized, err := newBlob.Serialize()
				if err != nil {
					continue
				}
				newHash, err := store.Write(serialized)
				if err != nil {
					continue
				}
				mergedTree.AddEntry("100644", file, newHash)
			}
		} else {
			// Complex case (deletions/additions) - mark as conflict
			conflicts = append(conflicts, file)
			// Use our version as fallback
			if ourHash != "" {
				blobData, err := store.Read(ourHash)
				if err != nil {
					continue
				}
				blob, err := object.DeserializeBlob(blobData)
				if err != nil {
					continue
				}
				newBlob := &object.Blob{Content: blob.Content}
				serialized, err := newBlob.Serialize()
				if err != nil {
					continue
				}
				newHash, err := store.Write(serialized)
				if err != nil {
					continue
				}
				mergedTree.AddEntry("100644", file, newHash)
			}
		}
	}

	// Serialize and write merged tree
	serialized, err := mergedTree.Serialize()
	if err != nil {
		return "", nil, err
	}

	mergedHash, err := store.Write(serialized)
	if err != nil {
		return "", nil, err
	}

	return mergedHash, conflicts, nil
}

func readFileContent(store *object.ObjectStore, hash string) string {
	data, err := store.Read(hash)
	if err != nil {
		return ""
	}
	blob, err := object.DeserializeBlob(data)
	if err != nil {
		return ""
	}
	return string(blob.Content)
}

// tagCmd manages tags
var tagCmd = &cobra.Command{
	Use:   "tag <name>",
	Short: "Create a tag",
	Long:  "Create a new tag at the current commit.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runTag(args[0])
	},
}

func runTag(name string) error {
	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize refs
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	ref := refs.NewRefs(neogitDir)

	// Get current commit hash
	head, err := ref.ReadHead()
	if err != nil {
		return fmt.Errorf("failed to read HEAD: %w", err)
	}

	var commitHash string
	if strings.HasPrefix(head, "ref:") {
		branchName := strings.TrimSpace(strings.TrimPrefix(head, "ref:"))
		commitHash, err = ref.ReadRef(branchName)
		if err != nil {
			return fmt.Errorf("failed to read branch ref: %w", err)
		}
	} else {
		commitHash = head
	}

	if commitHash == "" {
		return fmt.Errorf("no commits yet, cannot create tag")
	}

	// Create tag
	if err := ref.CreateTag(name, commitHash); err != nil {
		return fmt.Errorf("failed to create tag: %w", err)
	}

	fmt.Printf("Created tag %s at %s\n", name, commitHash[:7])
	return nil
}

// mergeCmd merges branches
var mergeCmd = &cobra.Command{
	Use:          "merge <branch>",
	Short:        "Merge a branch",
	Long:         "Merge the specified branch into the current branch.",
	Args:         cobra.ExactArgs(1),
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		useAI, _ := cmd.Flags().GetBool("ai")
		return runMerge(args[0], useAI)
	},
}

func runMerge(branch string, useAI bool) error {
	if useAI {
		return fmt.Errorf("AI merge resolution not yet implemented")
	}

	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize object store and refs
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	store := object.NewObjectStore(neogitDir)
	ref := refs.NewRefs(neogitDir)

	// Get current HEAD commit
	head, err := ref.ReadHead()
	if err != nil {
		return fmt.Errorf("failed to read HEAD: %w", err)
	}

	var ourCommitHash string
	// If head is a branch name, read the branch ref
	if head != "" && len(head) < 64 {
		ourCommitHash, err = ref.ReadRef("refs/heads/" + head)
		if err != nil {
			return fmt.Errorf("failed to read branch ref: %w", err)
		}
	} else {
		ourCommitHash = head
	}

	if ourCommitHash == "" {
		return fmt.Errorf("no commits yet, cannot merge")
	}

	// Get target branch commit
	theirCommitHash, err := ref.GetBranch(branch)
	if err != nil {
		return fmt.Errorf("failed to get branch %s: %w", branch, err)
	}

	if theirCommitHash == "" {
		return fmt.Errorf("branch %s has no commits", branch)
	}

	// Build commit DAG to find LCA
	dag := graph.NewDAG()

	// Walk commits to build DAG
	visited := make(map[string]bool)
	queue := []string{ourCommitHash, theirCommitHash}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if visited[current] {
			continue
		}
		visited[current] = true

		// Read commit
		data, err := store.Read(current)
		if err != nil {
			continue
		}

		commit, err := object.DeserializeCommit(data)
		if err != nil {
			continue
		}

		parents := []string{}
		if commit.Parent != "" {
			parents = append(parents, commit.Parent)
		}

		dag.AddNode(current, parents)
		queue = append(queue, parents...)
	}

	// Find LCA
	lca, err := dag.FindLCA(ourCommitHash, theirCommitHash)
	if err != nil {
		return fmt.Errorf("failed to find common ancestor: %w", err)
	}

	if verbose {
		fmt.Printf("Found common ancestor: %s\n", lca[:7])
	}

	// Read commits for three-way merge
	ourData, err := store.Read(ourCommitHash)
	if err != nil {
		return fmt.Errorf("failed to read our commit: %w", err)
	}
	ourCommit, err := object.DeserializeCommit(ourData)
	if err != nil {
		return fmt.Errorf("failed to deserialize our commit: %w", err)
	}

	theirData, err := store.Read(theirCommitHash)
	if err != nil {
		return fmt.Errorf("failed to read target commit: %w", err)
	}
	theirCommit, err := object.DeserializeCommit(theirData)
	if err != nil {
		return fmt.Errorf("failed to deserialize target commit: %w", err)
	}

	lcaData, err := store.Read(lca)
	if err != nil {
		return fmt.Errorf("failed to read LCA commit: %w", err)
	}
	lcaCommit, err := object.DeserializeCommit(lcaData)
	if err != nil {
		return fmt.Errorf("failed to deserialize LCA commit: %w", err)
	}

	// Perform three-way merge on trees
	mergedTreeHash, conflicts, err := mergeTrees(lcaCommit.TreeHash, ourCommit.TreeHash, theirCommit.TreeHash, store, cfg.RepoPath)
	if err != nil {
		return fmt.Errorf("failed to merge trees: %w", err)
	}

	if len(conflicts) > 0 {
		fmt.Printf("Merge completed with %d conflicts\n", len(conflicts))
		for _, conflict := range conflicts {
			fmt.Printf("  Conflict in: %s\n", conflict)
		}
		// Write conflicted files to working directory
		mergedTreeData, err := store.Read(mergedTreeHash)
		if err == nil {
			mergedTree, err := object.DeserializeTree(mergedTreeData)
			if err == nil {
				for _, entry := range mergedTree.Entries {
					blobData, err := store.Read(entry.Hash)
					if err != nil {
						continue
					}
					blob, err := object.DeserializeBlob(blobData)
					if err != nil {
						continue
					}
					filePath := filepath.Join(cfg.RepoPath, entry.Name)
					if err := os.WriteFile(filePath, blob.Content, 0644); err != nil {
						continue
					}
				}
			}
		}
		// Update index with conflicted content
		idx, err := index.LoadIndex(filepath.Join(neogitDir, "index"))
		if err == nil {
			idx.Clear()
			mergedTreeData, _ := store.Read(mergedTreeHash)
			if mergedTreeData != nil {
				mergedTree, _ := object.DeserializeTree(mergedTreeData)
				if mergedTree != nil {
					addTreeToIndex(mergedTreeHash, "", store, idx)
				}
			}
			idx.Save(filepath.Join(neogitDir, "index"))
		}
		fmt.Println("Automatic merge failed. Fix conflicts in the affected files then commit.")
		return nil
	} else {
		fmt.Println("Merge completed successfully")
	}

	// Get author info
	currentUser, err := user.Current()
	if err != nil {
		return fmt.Errorf("failed to get current user: %w", err)
	}
	author := cfg.Author
	if author == "" {
		author = currentUser.Username
	}
	email := cfg.Email
	if email == "" {
		email = currentUser.Username + "@localhost"
	}

	// Create merge commit
	mergeCommit := &object.Commit{
		TreeHash:    mergedTreeHash,
		Parent:      ourCommitHash,   // First parent
		MergeParent: theirCommitHash, // Second parent
		Author:      author,
		Email:       email,
		Time:        time.Now().Unix(),
		Message:     fmt.Sprintf("Merge branch '%s'", branch),
	}

	serialized, err := mergeCommit.Serialize()
	if err != nil {
		return fmt.Errorf("failed to serialize merge commit: %w", err)
	}

	mergeHash, err := store.Write(serialized)
	if err != nil {
		return fmt.Errorf("failed to write merge commit: %w", err)
	}

	// Update current branch - NEVER touch HEAD
	if head != "" && len(head) < 64 {
		// It's a branch name - update the branch ref
		if err := ref.WriteRef("refs/heads/"+head, mergeHash); err != nil {
			return fmt.Errorf("failed to update branch ref: %w", err)
		}
	}

	fmt.Printf("Merge commit created: %s\n", mergeHash[:7])
	return nil
}

// diffCmd shows changes between commits
var diffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Show changes",
	Long:  "Show changes between commits, commit and working tree, etc.",
	RunE: func(cmd *cobra.Command, args []string) error {
		semantic, _ := cmd.Flags().GetBool("semantic")
		return runDiff(semantic)
	},
}

func runDiff(semantic bool) error {
	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize object store
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	store := object.NewObjectStore(neogitDir)

	// Get HEAD commit tree
	ref := refs.NewRefs(neogitDir)
	head, err := ref.ReadHead()
	if err != nil {
		return fmt.Errorf("failed to read HEAD: %w", err)
	}

	// Load index
	idx, err := index.LoadIndex(filepath.Join(neogitDir, "index"))
	if err != nil {
		return fmt.Errorf("failed to load index: %w", err)
	}

	var headTreeHash string
	// Get commit hash from HEAD
	var commitHash string
	if head != "" && len(head) < 64 {
		// It's a branch name
		commitHash, err = ref.ReadRef("refs/heads/" + head)
		if err != nil {
			commitHash = ""
		}
	} else if head != "" {
		// It's a commit hash (detached HEAD)
		commitHash = head
	}

	// Get tree from commit
	if commitHash != "" {
		data, err := store.Read(commitHash)
		if err == nil {
			commit, err := object.DeserializeCommit(data)
			if err == nil {
				headTreeHash = commit.TreeHash
			}
		}
	}

	// Show diff between HEAD and working directory
	if headTreeHash != "" {
		treeData, err := store.Read(headTreeHash)
		if err == nil {
			tree, err := object.DeserializeTree(treeData)
			if err == nil {
				// Build map of tracked files
				trackedFiles := make(map[string]string)
				for _, entry := range tree.Entries {
					trackedFiles[entry.Name] = entry.Hash
				}

				// Check working directory
				filepath.Walk(cfg.RepoPath, func(path string, info os.FileInfo, err error) error {
					if err != nil {
						return nil
					}

					// Skip .neogit directory
					if strings.Contains(path, ".neogit") {
						return nil
					}

					relPath, err := filepath.Rel(cfg.RepoPath, path)
					if err != nil {
						return nil
					}

					if info.IsDir() {
						return nil
					}

					// Check if file is tracked
					if trackedHash, exists := trackedFiles[relPath]; exists {
						// Get old content
						oldData, err := store.Read(trackedHash)
						var oldContent string
						if err == nil {
							blob, err := object.DeserializeBlob(oldData)
							if err == nil {
								oldContent = string(blob.Content)
							}
						}

						// Get new content
						newContent, err := ioutil.ReadFile(path)
						if err != nil {
							return nil
						}

						// Show diff
						if oldContent != string(newContent) {
							if semantic {
								// Use semantic diff
								lang := detectLanguage(relPath)
								summary, err := getSemanticDiff(oldContent, string(newContent), lang)
								if err != nil {
									fmt.Printf("Error getting semantic diff: %v\n", err)
									// Fall back to regular diff
									fmt.Printf("diff --git a/%s b/%s\n", relPath, relPath)
									result := diff.DiffStrings(oldContent, string(newContent))
									fmt.Print(result.String())
								} else {
									fmt.Printf("Semantic changes in %s:\n", relPath)
									fmt.Println(summary)
								}
							} else {
								fmt.Printf("diff --git a/%s b/%s\n", relPath, relPath)
								result := diff.DiffStrings(oldContent, string(newContent))
								fmt.Print(result.String())
							}
						}
					}
					return nil
				})
			}
		}
	}

	// Show staged files
	if len(idx.Entries) > 0 {
		fmt.Println("\nStaged changes:")
		for _, entry := range idx.Entries {
			fmt.Printf("  new file: %s\n", entry.Path)
		}
	}

	return nil
}

// statsCmd shows repository statistics
var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show repository statistics",
	Long:  "Display analytics and statistics about the repository.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runStats()
	},
}

func runStats() error {
	// Get repository path
	repoDir, err := findRepoDir()
	if err != nil {
		return err
	}

	// Load config
	cfg, err := config.LoadConfig(repoDir)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize object store
	neogitDir := filepath.Join(cfg.RepoPath, ".neogit")
	store := object.NewObjectStore(neogitDir)

	// Get HEAD commit
	ref := refs.NewRefs(neogitDir)
	head, err := ref.ReadHead()
	if err != nil {
		return fmt.Errorf("failed to read HEAD: %w", err)
	}

	var currentHash string
	// If head is a branch name, read the branch ref
	if head != "" && !strings.Contains(head, "ref:") && len(head) < 64 {
		currentHash, err = ref.ReadRef("refs/heads/" + head)
		if err != nil {
			return fmt.Errorf("failed to read branch ref: %w", err)
		}
	} else {
		currentHash = head
	}

	if currentHash == "" {
		return fmt.Errorf("no commits yet")
	}

	// Collect statistics using BFS across all commits
	analytics := analytics.NewAnalytics()
	fileChanges := make(map[string]int)

	// BFS to walk all commits in the DAG
	visited := make(map[string]bool)
	queue := []string{currentHash}

	for len(queue) > 0 {
		currentHash := queue[0]
		queue = queue[1:]

		if visited[currentHash] {
			continue
		}
		visited[currentHash] = true

		data, err := store.Read(currentHash)
		if err != nil {
			continue
		}

		commit, err := object.DeserializeCommit(data)
		if err != nil {
			continue
		}

		// Read tree to count files
		treeData, err := store.Read(commit.TreeHash)
		if err == nil {
			tree, err := object.DeserializeTree(treeData)
			if err == nil {
				for _, entry := range tree.Entries {
					fileChanges[entry.Name]++
					analytics.UpdateFileStats(entry.Name, 0, 0)
				}
			}
		}

		// Add parents to queue
		if commit.Parent != "" && !visited[commit.Parent] {
			queue = append(queue, commit.Parent)
		}
		if commit.MergeParent != "" && !visited[commit.MergeParent] {
			queue = append(queue, commit.MergeParent)
		}
	}

	commitCount := len(visited)

	// Display statistics
	fmt.Println("Repository Statistics")
	fmt.Println("====================")
	fmt.Printf("Total Commits: %d\n", commitCount)
	fmt.Printf("Total Files: %d\n", len(fileChanges))

	if len(fileChanges) > 0 {
		fmt.Println("\nMost Modified Files:")
		limit := 10
		mostModified := analytics.GetMostModifiedFiles(limit)
		for _, fs := range mostModified {
			fmt.Printf("  %s: %d changes\n", fs.Path, fs.ChangeCount)
		}
	}

	return nil
}

// whenCmd searches commit history (AI feature)
var whenCmd = &cobra.Command{
	Use:   "when <query>",
	Short: "Search commit history",
	Long:  "Search through commit history to find when a query was introduced or modified.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runWhen(args[0])
	},
}

func runWhen(query string) error {
	fmt.Printf("Searching for: %s\n", query)
	// TODO: Implement time machine search
	return fmt.Errorf("when command not yet implemented")
}

// serveCmd starts the HTTP server
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start HTTP server",
	Long:  "Start the NeoGit HTTP server for the web dashboard.",
	RunE: func(cmd *cobra.Command, args []string) error {
		port, _ := cmd.Flags().GetString("port")
		return runServe(port)
	},
}

func runServe(port string) error {
	if port == "" {
		port = "8080"
	}

	// Execute the server binary
	fmt.Printf("Starting NeoGit server on port %s\n", port)
	fmt.Println("Note: Run 'make serve' to start the server with the web dashboard")
	return fmt.Errorf("use 'make serve' to start the full server")
}

func init() {
	// Add subcommands
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(commitCmd)
	rootCmd.AddCommand(logCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(branchCmd)
	rootCmd.AddCommand(checkoutCmd)
	rootCmd.AddCommand(tagCmd)
	rootCmd.AddCommand(mergeCmd)
	rootCmd.AddCommand(diffCmd)
	rootCmd.AddCommand(statsCmd)
	rootCmd.AddCommand(whenCmd)
	rootCmd.AddCommand(serveCmd)

	// Add flags
	commitCmd.Flags().StringP("message", "m", "", "Commit message")
	commitCmd.Flags().Bool("ai", false, "Use AI to generate commit message")
	logCmd.Flags().Bool("graph", false, "Show commit graph")
	mergeCmd.Flags().Bool("ai", false, "Use AI to resolve conflicts")
	diffCmd.Flags().Bool("semantic", false, "Show semantic diff using AST parsing")
	serveCmd.Flags().String("port", "8080", "Server port")
}
