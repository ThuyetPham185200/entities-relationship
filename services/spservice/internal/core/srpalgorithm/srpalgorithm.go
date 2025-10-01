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

	pool *WorkerPool
}

// NewSRPAlgorithmManager creates a manager with algorithm + worker pool
func NewSRPAlgorithmManager(base *algorithms.BaseAlgo, algoType AlgorithmType, numWorkers int, queueSize int) *SRPAlgorithmManager {
	m := &SRPAlgorithmManager{base: base}
	m.SetStrategy(algoType)
	m.pool = NewWorkerPool(m, numWorkers, queueSize)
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
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.strategy
}

// ShortestPath runs synchronously using current strategy
func (m *SRPAlgorithmManager) ShortestPath(start, end string) ([]string, error) {
	return m.GetStrategy().ShortestPath(start, end)
}

// Submit enqueues a shortest path query into the worker pool
func (m *SRPAlgorithmManager) Submit(start, end string) <-chan PathResult {
	resultC := make(chan PathResult, 1)
	query := PathQuery{
		Start:   start,
		End:     end,
		ResultC: resultC,
	}
	m.pool.Jobs <- query
	return resultC
}

// Stop stops the worker pool
func (m *SRPAlgorithmManager) Stop() {
	m.pool.Stop()
}
