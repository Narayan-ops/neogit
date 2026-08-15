package analytics

import (
	"fmt"
	"sort"
	"time"
)

type FileStats struct {
	Path          string
	ChangeCount   int
	LinesAdded    int
	LinesDeleted  int
	LastChanged   time.Time
	HotspotScore  int
}

type CommitStats struct {
	Hash        string
	Author      string
	Timestamp   time.Time
	Message     string
	FilesChanged int
	LinesAdded  int
	LinesDeleted int
}

type RepositoryStats struct {
	TotalCommits    int
	TotalFiles      int
	TotalLinesAdded int
	TotalLinesDeleted int
	FileStats       []FileStats
	CommitStats     []CommitStats
	CommitFrequency map[string]int // month -> count
}

type Analytics struct {
	stats *RepositoryStats
}

func NewAnalytics() *Analytics {
	return &Analytics{
		stats: &RepositoryStats{
			FileStats:       []FileStats{},
			CommitStats:     []CommitStats{},
			CommitFrequency: make(map[string]int),
		},
	}
}

func (a *Analytics) AddCommit(hash, author, message string, timestamp time.Time, filesChanged, linesAdded, linesDeleted int) {
	a.stats.TotalCommits++
	a.stats.TotalLinesAdded += linesAdded
	a.stats.TotalLinesDeleted += linesDeleted

	monthKey := timestamp.Format("2006-01")
	a.stats.CommitFrequency[monthKey]++

	a.stats.CommitStats = append(a.stats.CommitStats, CommitStats{
		Hash:         hash,
		Author:       author,
		Timestamp:    timestamp,
		Message:      message,
		FilesChanged: filesChanged,
		LinesAdded:   linesAdded,
		LinesDeleted: linesDeleted,
	})
}

func (a *Analytics) UpdateFileStats(path string, linesAdded, linesDeleted int) {
	// Find existing file stats
	found := false
	for i, fs := range a.stats.FileStats {
		if fs.Path == path {
			a.stats.FileStats[i].ChangeCount++
			a.stats.FileStats[i].LinesAdded += linesAdded
			a.stats.FileStats[i].LinesDeleted += linesDeleted
			a.stats.FileStats[i].LastChanged = time.Now()
			a.stats.FileStats[i].HotspotScore = a.calculateHotspotScore(&a.stats.FileStats[i])
			found = true
			break
		}
	}

	if !found {
		a.stats.TotalFiles++
		a.stats.FileStats = append(a.stats.FileStats, FileStats{
			Path:         path,
			ChangeCount:  1,
			LinesAdded:   linesAdded,
			LinesDeleted: linesDeleted,
			LastChanged:  time.Now(),
			HotspotScore: a.calculateHotspotScore(&FileStats{
				Path:         path,
				ChangeCount:  1,
				LinesAdded:   linesAdded,
				LinesDeleted: linesDeleted,
			}),
		})
	}
}

func (a *Analytics) calculateHotspotScore(fs *FileStats) int {
	// Hotspot score = change count * (lines added + lines deleted) / 100
	return (fs.ChangeCount * (fs.LinesAdded + fs.LinesDeleted)) / 100
}

func (a *Analytics) GetStats() *RepositoryStats {
	return a.stats
}

func (a *Analytics) GetMostModifiedFiles(limit int) []FileStats {
	sorted := make([]FileStats, len(a.stats.FileStats))
	copy(sorted, a.stats.FileStats)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].ChangeCount > sorted[j].ChangeCount
	})

	if limit > 0 && limit < len(sorted) {
		return sorted[:limit]
	}
	return sorted
}

func (a *Analytics) GetHotspotFiles(limit int) []FileStats {
	sorted := make([]FileStats, len(a.stats.FileStats))
	copy(sorted, a.stats.FileStats)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].HotspotScore > sorted[j].HotspotScore
	})

	if limit > 0 && limit < len(sorted) {
		return sorted[:limit]
	}
	return sorted
}

func (a *Analytics) PrintStats() {
	fmt.Println("=== Repository Statistics ===")
	fmt.Printf("Total commits: %d\n", a.stats.TotalCommits)
	fmt.Printf("Total files: %d\n", a.stats.TotalFiles)
	fmt.Printf("Code churn: +%d lines added, -%d lines deleted\n", 
		a.stats.TotalLinesAdded, a.stats.TotalLinesDeleted)
	
	fmt.Println("\nMost modified files:")
	for _, fs := range a.GetMostModifiedFiles(5) {
		fmt.Printf("  %s: %d changes\n", fs.Path, fs.ChangeCount)
	}

	fmt.Println("\nHotspot files:")
	for _, fs := range a.GetHotspotFiles(5) {
		level := "LOW"
		if fs.HotspotScore > 50 {
			level = "HIGH"
		} else if fs.HotspotScore > 20 {
			level = "MEDIUM"
		}
		fmt.Printf("  %s: %s (score: %d)\n", fs.Path, level, fs.HotspotScore)
	}

	fmt.Println("\nCommit frequency by month:")
	months := make([]string, 0, len(a.stats.CommitFrequency))
	for month := range a.stats.CommitFrequency {
		months = append(months, month)
	}
	sort.Strings(months)
	for _, month := range months {
		count := a.stats.CommitFrequency[month]
		bars := ""
		for i := 0; i < count; i++ {
			bars += "█"
		}
		fmt.Printf("  %s: %s %d\n", month, bars, count)
	}
}
