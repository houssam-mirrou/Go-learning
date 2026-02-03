// package main

// import (
// 	"fmt"
// 	"math/rand/v2"
// 	"time"
// )

// func slowWorker(ch chan int) {
// 	delay := rand.IntN(5)
// 	time.Sleep(time.Second * time.Duration(delay))
// 	ch <- delay
// }

// func main() {
// 	resultCh := make(chan int)
// 	go slowWorker(resultCh)
// 	select {
// 	case result := <-resultCh:
// 		fmt.Printf("Got result: %d", result)
// 	case <-time.After(time.Second * 2):
// 		fmt.Printf("This doesn't work\n")
// 	}
// 	close(resultCh)
// }
