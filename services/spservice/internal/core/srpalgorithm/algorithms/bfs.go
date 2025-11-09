package algorithms

import (
	"fmt"
)

// BFSAlgo implements GraphAlgo using Breadth-First Search
type BFSAlgo struct {
	*BaseAlgo
}

// NewBFSAlgo creates a BFSAlgo with the given ERGrap
func NewBFSAlgo(base *BaseAlgo) *BFSAlgo {
	return &BFSAlgo{BaseAlgo: base}
}

// ShortestPath finds the shortest path from start to end
func (b *BFSAlgo) ShortestPath(start, end string) ([]string, error) {
	visited := make(map[string]bool)
	parent := make(map[string]string)
	fmt.Printf("[BFSAlgo] finding ShortestPath with: %s - %s\n", start, end)

	queue := []string{start}
	visited[start] = true

	for len(queue) > 0 {
		fmt.Printf("[BFSAlgo] len(queue): %d\n", len(queue))
		node := queue[0]
		queue = queue[1:]

		if node == end {
			return buildPath(parent, start, end), nil
		}

		neighbors, err := b.Graph.GetNeighborsEntity(node)
		if err != nil {
			return nil, fmt.Errorf("[BFSAlgo] failed to get neighbors for %s: %w", node, err)
		}
		fmt.Printf("[BFSAlgo] neighbors of: %s\n", node)
		fmt.Println(neighbors)
		for _, neigh := range neighbors {
			if !visited[neigh] {
				visited[neigh] = true
				parent[neigh] = node
				queue = append(queue, neigh)
			}
		}
	}
	return nil, nil // no path found
}

// ExistsPath checks if a path exists
func (b *BFSAlgo) ExistsPath(start, end string) (bool, error) {
	path, err := b.ShortestPath(start, end)
	if err != nil {
		return false, err
	}
	return path != nil, nil
}

// Neighbors returns all immediate neighbors
func (b *BFSAlgo) Neighbors(entityID string) ([]string, error) {
	return b.Graph.GetNeighborsEntity(entityID)
}

// buildPath reconstructs the path from start to end
func buildPath(parent map[string]string, start, end string) []string {
	path := []string{}
	for at := end; at != ""; at = parent[at] {
		path = append([]string{at}, path...)
		if at == start {
			break
		}
	}
	fmt.Printf("[BFSAlgo] buildPath: \n")
	fmt.Println(path)
	return path
}
func (b *BFSAlgo) AllPaths(start, end string) ([][]string, error) {
	fmt.Printf("[BFSAlgo] finding AllPaths with: %s - %s\n", start, end)

	// Each element in the queue is a path (slice of nodes)
	queue := [][]string{{start}}
	allPaths := [][]string{}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]

		last := path[len(path)-1]
		if last == end {
			allPaths = append(allPaths, append([]string{}, path...))
			continue
		}

		neighbors, err := b.Graph.GetNeighborsEntity(last)
		if err != nil {
			fmt.Printf("[BFSAlgo] failed to get neighbors for %s: %w\n", last, err)
			continue
		}

		for _, neigh := range neighbors {
			// Avoid cycles
			if contains(path, neigh) {
				continue
			}

			newPath := append([]string{}, path...)
			newPath = append(newPath, neigh)
			queue = append(queue, newPath)
		}
	}

	fmt.Printf("[BFSAlgo] total paths found: %d\n", len(allPaths))
	return allPaths, nil
}

// Helper function to check if node already in path
func contains(path []string, node string) bool {
	for _, n := range path {
		if n == node {
			return true
		}
	}
	return false
}
