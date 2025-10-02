package main

import (
	"fmt"
	"spservice/utils/workers"
	"time"
)

// Example target function
func ShortestPath(a string, b string) string {
	return "Hello " + a + " and " + b
}

func Cam() string {
	return "Goodbye"
}

func main() {
	// Create a task
	task := workers.NewTask(1, ShortestPath, "me", "you")

	// Run it
	task.DoTask()

	// Print results
	for _, r := range task.Results {
		fmt.Println(r)
	}

	task = workers.NewTask(2, Cam)
	task.DoTask()

	// Print results
	for _, r := range task.Results {
		fmt.Println(r)
	}

	// Create pool with 3 workers
	pool := workers.NewWorkerPool(3)
	pool.Start()

	// Submit 10 tasks
	for i := 0; i < 10; i++ {
		n := i
		pool.Submit(func() {
			fmt.Printf("Task %d running\n", n)
			time.Sleep(500 * time.Millisecond)
		})
	}

	for i := 11; i < 20; i++ {
		n := i
		pool.Submit(func() {
			fmt.Printf("Task %d running\n", n)
			time.Sleep(500 * time.Millisecond)
		})
	}
	// Stop the pool after all tasks finish
	pool.Stop()
}
