// package main

// import (
// 	"fmt"
// 	"sync"
// 	"time"
// )

// type Job struct {
// 	ID   int
// 	Code string
// }

// func worker(id int, jobs <-chan Job, wg *sync.WaitGroup) {

// 	fmt.Printf("The Cook %d is starting to cook right now \n", id)

// 	for job := range jobs {
// 		fmt.Printf("The Cook Id %d is processing the %d\n", id, job.ID)
// 		time.Sleep(time.Second * 1)
// 		wg.Done()
// 	}

// }

// func main() {
// 	var jobs []Job = []Job{
// 		{
// 			ID:   0,
// 			Code: "cook the first order",
// 		},
// 		{
// 			ID:   1,
// 			Code: "cook second Order",
// 		},
// 		{
// 			ID:   2,
// 			Code: "cook third Order",
// 		},
// 		{
// 			ID:   3,
// 			Code: "cook fourth Order",
// 		},
// 		{
// 			ID:   4,
// 			Code: "cook fifth Order",
// 		},
// 		{
// 			ID:   5,
// 			Code: "cook sixth Order",
// 		},
// 	}
// 	var wg sync.WaitGroup
// 	wg.Add(len(jobs))
// 	job_chanel := make(chan Job)
// 	for w := 1; w <= 3; w++ {
// 		go worker(w, job_chanel, &wg)
// 	}
// 	for _, job := range jobs {
// 		job_chanel <- job
// 	}
// 	close(job_chanel)

// 	wg.Wait()
// 	fmt.Printf("Job is finished")

// }
