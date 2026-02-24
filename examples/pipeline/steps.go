package main

import (
	"fmt"
	"time"
)

type Step[T any] interface {
	Execute(data T) T
}

type Step1 struct{}

func (s Step1) Execute(data string) string {
	fmt.Println("Step 1 processing:", data)
	time.Sleep(100 * time.Millisecond)
	return data + " -> Step1"
}

type Step2 struct{}

func (s Step2) Execute(data string) string {
	fmt.Println("Step 2 processing:", data)
	time.Sleep(200 * time.Millisecond)
	return data + " -> Step2"
}

type Step3 struct{}

func (s Step3) Execute(data string) string {
	fmt.Println("Step 3 processing:", data)
	time.Sleep(500 * time.Millisecond)
	return data + " -> Step3"
}
