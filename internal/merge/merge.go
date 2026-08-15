package merge

import (
	"fmt"
	"io/ioutil"
	"strings"

	"github.com/yourusername/neogit/internal/diff"
)

type MergeResult struct {
	Content     string
	Conflicts   []Conflict
	HasConflict bool
}

type Conflict struct {
	Path      string
	Ancestor  string
	Ours      string
	Theirs    string
	StartLine int
}

// ThreeWayMerge performs a three-way merge
func ThreeWayMerge(ancestor, ours, theirs []string) *MergeResult {
	result := &MergeResult{
		Conflicts:   []Conflict{},
		HasConflict: false,
	}

	// Diff ancestor -> ours
	diffOurs := diff.MyersDiff(ancestor, ours)
	// Diff ancestor -> theirs
	diffTheirs := diff.MyersDiff(ancestor, theirs)

	// Check if there are any conflicts by comparing the diffs
	hasConflict := false
	for i := 0; i < len(diffOurs.Hunks) && i < len(diffTheirs.Hunks); i++ {
		if diffOurs.Hunks[i].Op != diff.DiffEqual || diffTheirs.Hunks[i].Op != diff.DiffEqual {
			if len(diffOurs.Hunks[i].Lines) != len(diffTheirs.Hunks[i].Lines) ||
				strings.Join(diffOurs.Hunks[i].Lines, "") != strings.Join(diffTheirs.Hunks[i].Lines, "") {
				hasConflict = true
				break
			}
		}
	}

	if hasConflict {
		// Conflict detected - output only conflict markers with full ours and theirs content
		conflict := Conflict{
			Ancestor:  strings.Join(ancestor, "\n"),
			Ours:      strings.Join(ours, "\n"),
			Theirs:    strings.Join(theirs, "\n"),
			StartLine: 0,
		}
		result.Conflicts = append(result.Conflicts, conflict)
		result.HasConflict = true

		// Build conflict output with only markers and content
		merged := []string{
			"<<<<<<< ours",
		}
		merged = append(merged, ours...)
		merged = append(merged, "=======")
		merged = append(merged, theirs...)
		merged = append(merged, ">>>>>>> theirs")

		result.Content = strings.Join(merged, "\n")
		// Ensure the closing marker is present with trailing newline
		if !strings.Contains(result.Content, ">>>>>>> theirs") {
			result.Content += "\n>>>>>>> theirs\n"
		} else {
			result.Content += "\n"
		}
		return result
	}

	// No conflict - clean merge, use ours version
	result.Content = strings.Join(ours, "\n")
	return result
}

// extractChangedContent extracts only the inserted/deleted lines from a diff hunk
// skipping DiffEqual (unchanged) lines which represent ancestor content
func extractChangedContent(hunk diff.DiffHunk) string {
	var content []string
	if hunk.Op != diff.DiffEqual {
		for _, line := range hunk.Lines {
			content = append(content, line)
		}
	}
	return strings.Join(content, "\n")
}

func MergeFiles(ancestorPath, ourPath, theirPath string) (*MergeResult, error) {
	// Read files
	ancestorContent, err := readFile(ancestorPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read ancestor: %w", err)
	}

	ourContent, err := readFile(ourPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read our version: %w", err)
	}

	theirContent, err := readFile(theirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read their version: %w", err)
	}

	ancestorLines := strings.Split(ancestorContent, "\n")
	ourLines := strings.Split(ourContent, "\n")
	theirLines := strings.Split(theirContent, "\n")

	result := ThreeWayMerge(ancestorLines, ourLines, theirLines)
	result.Conflicts[0].Path = ourPath

	return result, nil
}

func readFile(path string) (string, error) {
	content, err := ioutil.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}
