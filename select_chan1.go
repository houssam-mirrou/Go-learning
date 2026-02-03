package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func worker(id int, results chan<- int, done <-chan struct{}) {
	delay := rand.IntN(5) + 1
	fmt.Printf("Worker %d will take %d seconds\n", id, delay)

	select {
	case <-time.After(time.Duration(delay) * time.Second):
		results <- id
	case <-done:
		fmt.Printf("Worker %d stopped early\n", id)
		return
	}
}

func main() {
	results := make(chan int)
	done := make(chan struct{})

	for w := 1; w <= 5; w++ {
		go worker(w, results, done)
	}

	winner := <-results
	fmt.Printf("\n🏆 Worker %d finished first!\n", winner)

	close(done) // tells other workers to stop

	time.Sleep(time.Second) // let stop messages print
}
