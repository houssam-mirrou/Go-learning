// package main

// import (
// 	"crypto/rand"
// 	"fmt"
// 	"math/big"
// 	"sync"
// 	"time"
// )

// type Job struct {
// 	ID   int
// 	Code string
// }

// type Result struct {
// 	ID     int
// 	CookID int
// 	JobID  int
// }

// func worker(id int, jobs <-chan Job, results chan Result, wg *sync.WaitGroup) {
// 	for job := range jobs {
// 		fmt.Printf("the worker %d is now working on job %d with code: %s\n", id, job.ID, job.Code)
// 		time.Sleep(time.Second)
// 		n, err := rand.Int(rand.Reader, big.NewInt(100))
// 		var result Result
// 		if err == nil {
// 			var temp_int int = int(n.Int64())
// 			result = Result{
// 				ID:     temp_int,
// 				CookID: id,
// 				JobID:  job.ID,
// 			}
// 		}
// 		results <- result
// 		wg.Done()
// 	}

// }

// func send_jobs(jobs []Job, ch <-chan Job) {
// 	for job := range jobs {
// 		worker()
// 	}
// }

// func main() {
// 	// var jobs []Job = []Job{
// 	// 	{
// 	// 		ID:   0,
// 	// 		Code: "hello",
// 	// 	},
// 	// 	{
// 	// 		ID:   1,
// 	// 		Code: "hello",
// 	// 	},
// 	// 	{
// 	// 		ID:   2,
// 	// 		Code: "hello",
// 	// 	},
// 	// 	{
// 	// 		ID:   3,
// 	// 		Code: "hello",
// 	// 	},
// 	// 	{
// 	// 		ID:   4,
// 	// 		Code: "hello",
// 	// 	},
// 	// }
// 	// var wait_group sync.WaitGroup
// 	// wait_group.Add(3)
// 	// var result_channel = make(chan Result)
// 	// var job_chanel = make(chan Job)
// 	// for w := 1; w <= 3; w++ {
// 	// 	go worker(w, result_channel, job_chanel, &wait_group)
// 	// }
// 	// for _, job := range jobs {
// 	// 	job_chanel <- job
// 	// }

// 	// for i := 0; i < len(jobs); i++ {
// 	// 	result := <-result_channel
// 	// 	fmt.Println(result)
// 	// }

// 	// close(result_channel)
// 	// close(job_chanel)

// 	// wait_group.Wait()
// jobs := []Job{
// 	{0, "hello"},
// 	{1, "hello"},
// 	{2, "hello"},
// 	{3, "hello"},
// 	{4, "hello"},
// }

// jobChannel := make(chan Job)
// resultChannel := make(chan Result)

// var wg sync.WaitGroup

// // 🔹 Start 3 workers
// numWorkers := 3
// wg.Add(numWorkers)
// for w := 1; w <= numWorkers; w++ {
// 	go worker(w, jobChannel, resultChannel, &wg)
// }

// // 🔹 Send jobs in a separate goroutine
// go func() {
// 	for _, job := range jobs {
// 		jobChannel <- job
// 	}
// 	close(jobChannel) // no more jobs
// }()

// // 🔹 Close results AFTER all workers finish
// go func() {
// 	wg.Wait()
// 	close(resultChannel)
// }()

// // 🔹 Collect results
// for result := range resultChannel {
// 	fmt.Printf("✅ Result received: %+v\n", result)
// }

// fmt.Println("🎉 All jobs processed!")

// }
