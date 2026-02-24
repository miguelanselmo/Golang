package main

import (
	"examples/worker/task"
	"examples/worker/worker"
	"fmt"
)

func main() {
	// Create new tasks

	tasks := []task.Task{
		&task.EmailTask{Email: "email1@codeheim.io", Subject: "test", Body: "test"},
		&task.ImageProcessingTask{ImageUrl: "/images/sample1.jpg", Operation: "resize"},
		&task.EmailTask{Email: "email2@codeheim.io", Subject: "test", Body: "test"},
		&task.ImageProcessingTask{ImageUrl: "/images/sample2.jpg", Operation: "resize"},
		&task.EmailTask{Email: "email3@codeheim.io", Subject: "test", Body: "test"},
		&task.ImageProcessingTask{ImageUrl: "/images/sample3.jpg", Operation: "resize"},
		&task.EmailTask{Email: "email4@codeheim.io", Subject: "test", Body: "test"},
		&task.ImageProcessingTask{ImageUrl: "/images/sample4.jpg", Operation: "resize"},
		&task.EmailTask{Email: "email5@codeheim.io", Subject: "test", Body: "test"},
		&task.ImageProcessingTask{ImageUrl: "/images/sample5.jpg", Operation: "resize"},
	}

	// Create a worker pool
	wp := worker.NewWorkerPool(3, tasks)

	// Run the pool
	wp.Run()
	fmt.Println("All tasks have been processed!")
}
