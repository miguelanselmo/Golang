package task

import (
	"fmt"
	"time"
)

// Task represents a unit of work to be processed by the worker pool.
type Task interface {
	Process() error
}

type EmailTask struct {
	Email   string
	Subject string
	Body    string
}

func (e *EmailTask) Process() error {
	// Simulate sending an email
	// In a real implementation, this would involve SMTP or an email service API
	fmt.Printf("%s - Sending email to %s with subject: %s\n", time.Now().Format(time.RFC3339), e.Email, e.Subject)
	time.Sleep(500 * time.Millisecond)
	return nil
}

type ImageProcessingTask struct {
	ImageUrl  string
	Operation string
}

func (i *ImageProcessingTask) Process() error {
	// Simulate image processing
	// In a real implementation, this would involve image manipulation libraries
	fmt.Printf("%s - Processing image at %s with operation: %s\n", time.Now().Format(time.RFC3339), i.ImageUrl, i.Operation)
	time.Sleep(5 * time.Second)
	return nil
}
