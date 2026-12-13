package main

import (
	// "fmt"
	"sync"
)

func main() {

}

func Semaphore() {
	var wg sync.WaitGroup
	wg.Add(20)
	sem := make(chan struct {}, 5)
}
