package workers

import (
	"spservice/utils/workers"
	"spservice/utils/workers/processor"
)

type Worker struct {
	processor.BaseProcessor
	Tasks *TaskQueue
}

func NewWorker(numworkers int, tasks int) *Worker {
	s := &Worker{
		Tasks: workers.NewTaskQueue(tasks),
	}
	s.Init(s)
	return s
}

// RunningTask implement từ ServerProcessor
func (s *Worker) RunningTask() {

}
