package algorithms

import "spservice/internal/infra/store"

// GraphAlgo defines the basic graph algorithms interface
type GraphAlgo interface {
	// ShortestPath finds the shortest path between two entities
	ShortestPath(start, end string) ([]string, error)

	AllPaths(start, end string) ([][]string, error)

	// ExistsPath checks if there is any path between two entities
	ExistsPath(start, end string) (bool, error)

	// Neighbors returns all immediate neighbors of a given entity
	Neighbors(entityID string) ([]string, error)
}

// BaseAlgo is a helper struct to be embedded in algorithms
type BaseAlgo struct {
	Graph *store.ERGrap
}
