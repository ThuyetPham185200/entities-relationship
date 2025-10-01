package algo

import (
	"sync"
)

// PathQuery represents a request to find a shortest path
type PathQuery struct {
	Start   string
	End     string
	ResultC chan PathResult
}

// PathResult represents the result of a shortest path query
type PathResult struct {
	Path []string
	Err  error
}

// WorkerPool executes shortest path queries concurrently
type WorkerPool struct {
	manager *SRPAlgorithmManager
	Jobs    chan PathQuery // public job channel (queue)
	wg      sync.WaitGroup
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(manager *SRPAlgorithmManager, numWorkers int, queueSize int) *WorkerPool {
	wp := &WorkerPool{
		manager: manager,
		Jobs:    make(chan PathQuery, queueSize),
	}
	wp.start(numWorkers)
	return wp
}

func (wp *WorkerPool) start(numWorkers int) {
	for i := 0; i < numWorkers; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}
}

func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()
	for job := range wp.Jobs {
		path, err := wp.manager.ShortestPath(job.Start, job.End)
		job.ResultC <- PathResult{Path: path, Err: err}
	}
}

// Stop gracefully shuts down the pool
func (wp *WorkerPool) Stop() {
	close(wp.Jobs)
	wp.wg.Wait()
}
