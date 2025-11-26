package algorithms

import (
	"fmt"
	"strings"
)

// PathConfig holds configuration for path finding
type PathConfig struct {
	MaxDepth int // Maximum depth to search (0 = use default)
	MaxPaths int // Maximum number of paths to find (0 = use default)
}

// DefaultPathConfig returns default configuration
func DefaultPathConfig() PathConfig {
	return PathConfig{
		MaxDepth: 10,
		MaxPaths: 2,
	}
}

// BFSAlgo implements GraphAlgo using Breadth-First Search
type BFSAlgo struct {
	*BaseAlgo
	config PathConfig
}

// NewBFSAlgo creates a BFSAlgo with the given ERGrap
func NewBFSAlgo(base *BaseAlgo) *BFSAlgo {
	return &BFSAlgo{BaseAlgo: base, config: DefaultPathConfig()}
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

func (b *BFSAlgo) AllPaths(start, end string) (paths [][]string, err error) {
	// Apply defaults if not set
	if b.config.MaxDepth <= 0 {
		b.config.MaxDepth = 10
	}
	if b.config.MaxPaths <= 0 {
		b.config.MaxPaths = 1000
	}

	fmt.Printf("[BFSAlgo] finding AllPaths with cycle detection: %s -> %s (maxDepth: %d, maxPaths: %d)\n",
		start, end, b.config.MaxDepth, b.config.MaxPaths)

	// Validate inputs
	if start == "" || end == "" {
		return nil, fmt.Errorf("[BFSAlgo] start and end cannot be empty")
	}

	// Check if nodes exist
	if !b.Graph.EntityIDExisted(start) {
		return nil, fmt.Errorf("[BFSAlgo] start node '%s' does not exist", start)
	}
	fmt.Printf("[BFSAlgo] found start node: %s in graph\n", start)

	if !b.Graph.EntityIDExisted(end) {
		return nil, fmt.Errorf("[BFSAlgo] end node '%s' does not exist", end)
	}
	fmt.Printf("[BFSAlgo] found end node: %s in graph\n", end)

	// Early return if start == end
	if start == end {
		return [][]string{{start}}, nil
	}

	type state struct {
		path    []string
		visited map[string]bool
		depth   int
	}

	queue := []state{{
		path:    []string{start},
		visited: map[string]bool{start: true},
		depth:   0,
	}}

	allPaths := make([][]string, 0, 100)
	cycleMap := make(map[string]bool) // To avoid duplicate cycle reporting
	pathsFound := 0
	cyclesFound := 0
	nodesExplored := 0

	// Limit for cycles detection (optional, can be configured)
	maxCycles := 100 // Limit cycles to prevent explosion

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		nodesExplored++

		last := current.path[len(current.path)-1]

		// Check depth limit
		if current.depth >= b.config.MaxDepth {
			fmt.Printf("[BFSAlgo] reached max depth at node: %s (depth: %d)\n", last, current.depth)
			continue
		}

		// Get neighbors
		neighbors, err := b.Graph.GetNeighborsEntity(last)
		if err != nil {
			fmt.Printf("[BFSAlgo] failed to get neighbors for '%s': %v\n", last, err)
			continue
		}

		fmt.Printf("[BFSAlgo] exploring node '%s': found %d neighbor(s) at depth %d\n",
			last, len(neighbors), current.depth)

		for _, neigh := range neighbors {
			// Cycle detected (neighbor is already in current path)
			if current.visited[neigh] {
				// Only record cycle if we haven't hit the cycle limit
				if cyclesFound < maxCycles {
					cyclePath := make([]string, len(current.path)+1)
					copy(cyclePath, current.path)
					cyclePath[len(current.path)] = neigh

					// Create a unique key for this cycle to avoid duplicates
					cycleKey := createCycleKey(cyclePath)

					if !cycleMap[cycleKey] {
						cycleMap[cycleKey] = true
						cyclesFound++
						fmt.Printf("[BFSAlgo] ⚠ cycle #%d detected: %v\n", cyclesFound, cyclePath)

						if cyclesFound >= maxCycles {
							fmt.Printf("[BFSAlgo] reached max cycles limit (%d)\n", maxCycles)
						}
					}
				}
				continue
			}

			// Check if we reached the end node
			if neigh == end {
				pathCopy := make([]string, len(current.path)+1)
				copy(pathCopy, current.path)
				pathCopy[len(current.path)] = neigh

				allPaths = append(allPaths, pathCopy)
				pathsFound++

				fmt.Printf("[BFSAlgo] ✓ path #%d found (length: %d): %v\n",
					pathsFound, len(pathCopy), pathCopy)

				// Check if we've found enough paths
				if pathsFound >= b.config.MaxPaths {
					fmt.Printf("[BFSAlgo] reached max paths limit (%d)\n", b.config.MaxPaths)
					fmt.Printf("[BFSAlgo] search complete: explored %d nodes, found %d path(s)\n",
						nodesExplored, len(allPaths))
					return allPaths, nil
				}
				continue
			}

			// Continue exploration
			newVisited := make(map[string]bool, len(current.visited)+1)
			for k, v := range current.visited {
				newVisited[k] = v
			}
			newVisited[neigh] = true

			newPath := make([]string, len(current.path)+1)
			copy(newPath, current.path)
			newPath[len(current.path)] = neigh

			queue = append(queue, state{
				path:    newPath,
				visited: newVisited,
				depth:   current.depth + 1,
			})
		}
	}

	fmt.Printf("[BFSAlgo] search complete: explored %d nodes, found %d path(s)\n",
		nodesExplored, len(allPaths))

	if len(allPaths) == 0 {
		return nil, fmt.Errorf("[BFSAlgo] no path found from '%s' to '%s'", start, end)
	}

	return allPaths, nil
}

// createCycleKey creates a unique key for a cycle to avoid duplicates
// This handles cycles that are the same but start from different points
func createCycleKey(cycle []string) string {
	if len(cycle) == 0 {
		return ""
	}

	// For cycles, we want to normalize them so [A,B,C,A] and [B,C,A,B] are considered the same
	// Find the lexicographically smallest rotation
	minRotation := cycle
	for i := 1; i < len(cycle)-1; i++ { // -1 because last element is the cycle back
		rotation := append(cycle[i:len(cycle)-1], cycle[0:i]...)
		rotation = append(rotation, rotation[0]) // Add back the cycle node
		if strings.Join(rotation, ",") < strings.Join(minRotation, ",") {
			minRotation = rotation
		}
	}

	return strings.Join(minRotation, "->")
}
