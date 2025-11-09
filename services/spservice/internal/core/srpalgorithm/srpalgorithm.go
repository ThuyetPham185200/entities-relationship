package algo

import (
	"spservice/internal/core/srpalgorithm/algorithms"
	"sync"
)

// AlgorithmType defines available algorithms
type AlgorithmType string

const (
	BFS AlgorithmType = "BFS"
)

// SRPAlgorithmManager manages algorithms (Strategy pattern)
type SRPAlgorithmManager struct {
	base     *algorithms.BaseAlgo
	strategy algorithms.GraphAlgo
	mu       sync.RWMutex
}

// NewSRPAlgorithmManager creates a manager with algorithm + worker pool
func NewSRPAlgorithmManager(base *algorithms.BaseAlgo, algoType AlgorithmType) *SRPAlgorithmManager {
	m := &SRPAlgorithmManager{base: base}
	m.SetStrategy(algoType)
	return m
}

// SetStrategy sets which algorithm to use
func (m *SRPAlgorithmManager) SetStrategy(algoType AlgorithmType) {
	m.mu.Lock()
	defer m.mu.Unlock()

	switch algoType {
	case BFS:
		m.strategy = algorithms.NewBFSAlgo(m.base)
	default:
		m.strategy = algorithms.NewBFSAlgo(m.base)
	}
}

// GetStrategy returns the current algorithm
func (m *SRPAlgorithmManager) GetStrategy() algorithms.GraphAlgo {
	return m.strategy
}

// ShortestPath runs synchronously using current strategy
func (m *SRPAlgorithmManager) ShortestPath(start, end string) ([]string, error) {
	return m.GetStrategy().ShortestPath(start, end)
}

// AllPaths runs synchronously using current strategy
func (m *SRPAlgorithmManager) AllPaths(start, end string) ([][]string, error) {
	return m.GetStrategy().AllPaths(start, end)
}
