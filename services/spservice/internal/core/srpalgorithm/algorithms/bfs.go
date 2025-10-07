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

	queue := []string{start}
	visited[start] = true

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node == end {
			return buildPath(parent, start, end), nil
		}

		neighbors, err := b.Graph.GetNeighborsEntity(node)
		if err != nil {
			return nil, fmt.Errorf("[BFSAlgo] failed to get neighbors for %s: %w", node, err)
		}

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
	return path
}
