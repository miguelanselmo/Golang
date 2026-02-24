package worker

import (
	"examples/worker/task"
	"sync"
)

type Worker interface {
	Run() error
}

type WorkerPool struct {
	Tasks       []task.Task
	concurrency int
	tasksChan   chan task.Task
	wg          sync.WaitGroup
}

func NewWorkerPool(concurrency int, tasks []task.Task) *WorkerPool {
	wp := &WorkerPool{
		Tasks:       tasks,
		concurrency: concurrency,
		tasksChan:   make(chan task.Task, concurrency),
	}
	return wp
}

// Functions to execute the worker pool
func (wp *WorkerPool) worker() {
	for task := range wp.tasksChan {
		task.Process()
		wp.wg.Done()
	}
}

func (wp *WorkerPool) Run() {
	// Initialize the tasks channel
	wp.tasksChan = make(chan task.Task, len(wp.Tasks))

	// Start workers
	for i := 0; i < wp.concurrency; i++ {
		go wp.worker()
	}

	// Send tasks to the tasks channel
	wp.wg.Add(len(wp.Tasks))
	for _, task := range wp.Tasks {
		wp.tasksChan <- task
	}
	close(wp.tasksChan)

	// Wait for all tasks to finish
	wp.wg.Wait()
}
