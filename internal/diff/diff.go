package diff

type DiffOp int

const (
	DiffEqual DiffOp = iota
	DiffInsert
	DiffDelete
)

type DiffHunk struct {
	Op    DiffOp
	Lines []string
}

type DiffResult struct {
	Hunks []DiffHunk
}

// MyersDiff implements the Myers diff algorithm
func MyersDiff(oldLines, newLines []string) *DiffResult {
	// Build edit graph and find shortest path
	m := len(oldLines)
	n := len(newLines)

	// Maximum possible edit distance
	maxD := m + n
	trace := make([]map[int]int, maxD+2)

	for d := 0; d <= maxD; d++ {
		trace[d] = make(map[int]int)
		for k := -d; k <= d; k += 2 {
			var x, y int
			if d == 0 {
				x = 0
			} else if k == -d || (k != d && trace[d-1][k-1] < trace[d-1][k+1]) {
				x = trace[d-1][k+1]
			} else {
				x = trace[d-1][k-1] + 1
			}
			y = x - k

			// Extend diagonal as far as possible
			for x < m && y < n && oldLines[x] == newLines[y] {
				x++
				y++
			}

			trace[d][k] = x

			if x >= m && y >= n {
				// Reached the end - backtrack to find edit script
				return backtrack(trace, d, k, oldLines, newLines)
			}
		}
	}

	return &DiffResult{Hunks: []DiffHunk{}}
}

func backtrack(trace []map[int]int, d, k int, oldLines, newLines []string) *DiffResult {
	var hunks []DiffHunk
	x := len(oldLines)
	y := len(newLines)

	for d > 0 {
		var kPrev int
		if k == -d || (k != d && trace[d-1][k-1] < trace[d-1][k+1]) {
			kPrev = k + 1
		} else {
			kPrev = k - 1
		}

		xPrev := trace[d-1][kPrev]
		yPrev := xPrev - kPrev

		// Add diagonal matches
		for x > xPrev+1 || y > yPrev+1 {
			x--
			y--
			hunks = append([]DiffHunk{{Op: DiffEqual, Lines: []string{oldLines[x]}}}, hunks...)
		}

		// Add edit operation
		if x > xPrev {
			hunks = append([]DiffHunk{{Op: DiffDelete, Lines: []string{oldLines[x-1]}}}, hunks...)
			x--
		}
		if y > yPrev {
			hunks = append([]DiffHunk{{Op: DiffInsert, Lines: []string{newLines[y-1]}}}, hunks...)
			y--
		}

		d--
		k = kPrev
	}

	return &DiffResult{Hunks: hunks}
}

func (d *DiffResult) String() string {
	var result string
	for _, hunk := range d.Hunks {
		for _, line := range hunk.Lines {
			switch hunk.Op {
			case DiffEqual:
				result += "  " + line + "\n"
			case DiffInsert:
				result += "+ " + line + "\n"
			case DiffDelete:
				result += "- " + line + "\n"
			}
		}
	}
	return result
}

func DiffStrings(old, new string) *DiffResult {
	oldLines := splitLines(old)
	newLines := splitLines(new)
	return MyersDiff(oldLines, newLines)
}

func splitLines(s string) []string {
	lines := []string{}
	current := ""
	for _, r := range s {
		if r == '\n' {
			lines = append(lines, current+string(r))
			current = ""
		} else if r == '\r' {
			continue
		} else {
			current += string(r)
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}
