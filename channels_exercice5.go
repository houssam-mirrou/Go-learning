// package main

// import (
// 	"crypto/rand"
// 	"fmt"
// 	"math/big"
// 	"sync"
// 	"time"
// )

// type Job struct {
// 	ID int
// }

// type Result struct {
// 	JobID  int
// 	Status string
// }

// func worker(id int, job_chan <-chan Job, result chan Result, wg *sync.WaitGroup) {
// 	for job := range job_chan {
// 		fmt.Printf("We are starting to work on this %d job\n", job.ID)
// 		done := make(chan bool)
// 		go func(j Job) {
// 			n, _ := rand.Int(rand.Reader, big.NewInt(3))
// 			sleepTime := time.Duration(n.Int64()) * time.Second
// 			time.Sleep(sleepTime)
// 			done <- true
// 		}(job)
// 		select {
// 		case <-done:
// 			result <- Result{JobID: job.ID, Status: "Done"}
// 		case <-time.After(time.Second * 2):
// 			result <- Result{JobID: job.ID, Status: "Took too much time"}
// 		}

// 		wg.Done()
// 	}
// }

// func main() {
// 	jobs := []Job{
// 		{ID: 0},
// 		{ID: 1},
// 		{ID: 2},
// 		{ID: 3},
// 		{ID: 4},
// 		{ID: 5},
// 		{ID: 6},
// 		{ID: 7},
// 		{ID: 8},
// 		{ID: 9},
// 	}

// 	job_chan := make(chan Job)
// 	res_chan := make(chan Result)
// 	var wg sync.WaitGroup
// 	wg.Add(len(jobs))
// 	for w := 1; w <= 3; w++ {
// 		go worker(w, job_chan, res_chan, &wg)
// 	}

// 	go func() {
// 		for _, job := range jobs {
// 			job_chan <- job
// 		}
// 		close(job_chan)
// 	}()

// 	go func() {
// 		wg.Wait()
// 		close(res_chan)
// 	}()

// 	for res := range res_chan {
// 		fmt.Printf("Job %d → %s\n", res.JobID, res.Status)
// 	}

// 	fmt.Println("All jobs processed.")

// }
