package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	Semaphore()
}

func Semaphore() {
	var wg sync.WaitGroup

	totalTasks := 20
	maxConcurrency := 5

	wg.Add(totalTasks)

	// Semaphore channel
	sem := make(chan struct{}, maxConcurrency)

	for i := 1; i <= totalTasks; i++ {
		// Your logic here
	}

	wg.Wait()
}