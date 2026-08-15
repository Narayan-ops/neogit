package graph

import (
	"container/list"
	"fmt"
)

func (d *DAG) TopologicalSort() ([]string, error) {
	inDegree := make(map[string]int)
	queue := []string{}

	// Calculate in-degrees
	for hash := range d.nodes {
		inDegree[hash] = 0
	}
	for _, node := range d.nodes {
		for _, parent := range node.Parents {
			inDegree[parent]++
		}
	}

	// Find nodes with in-degree 0
	for hash, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, hash)
		}
	}

	var result []string
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Decrease in-degree of children
		children := d.GetChildren(current)
		for _, child := range children {
			inDegree[child]--
			if inDegree[child] == 0 {
				queue = append(queue, child)
			}
		}
	}

	if len(result) != len(d.nodes) {
		return nil, fmt.Errorf("cycle detected in DAG")
	}

	return result, nil
}

func (d *DAG) BFS(start string) []string {
	visited := make(map[string]bool)
	queue := list.New()
	var result []string

	queue.PushBack(start)
	visited[start] = true

	for queue.Len() > 0 {
		current := queue.Remove(queue.Front()).(string)
		result = append(result, current)

		children := d.GetChildren(current)
		for _, child := range children {
			if !visited[child] {
				visited[child] = true
				queue.PushBack(child)
			}
		}
	}

	return result
}

func (d *DAG) DFS(start string) []string {
	visited := make(map[string]bool)
	var result []string

	var dfs func(string)
	dfs = func(hash string) {
		visited[hash] = true
		result = append(result, hash)

		children := d.GetChildren(hash)
		for _, child := range children {
			if !visited[child] {
				dfs(child)
			}
		}
	}

	dfs(start)
	return result
}

func (d *DAG) FindLCA(hash1, hash2 string) (string, error) {
	// Find all ancestors of hash1
	ancestors1 := make(map[string]bool)
	queue := list.New()
	queue.PushBack(hash1)
	ancestors1[hash1] = true

	for queue.Len() > 0 {
		current := queue.Remove(queue.Front()).(string)
		parents := d.GetParents(current)
		for _, parent := range parents {
			if !ancestors1[parent] {
				ancestors1[parent] = true
				queue.PushBack(parent)
			}
		}
	}

	// BFS from hash2 to find first common ancestor
	queue = list.New()
	queue.PushBack(hash2)
	visited := make(map[string]bool)
	visited[hash2] = true

	for queue.Len() > 0 {
		current := queue.Remove(queue.Front()).(string)
		if ancestors1[current] {
			return current, nil
		}

		parents := d.GetParents(current)
		for _, parent := range parents {
			if !visited[parent] {
				visited[parent] = true
				queue.PushBack(parent)
			}
		}
	}

	return "", fmt.Errorf("no common ancestor found")
}
