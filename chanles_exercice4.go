// package main

// import (
// 	"fmt"
// 	"sync"
// 	"time"
// )

// type Snippet struct {
// 	ID   int
// 	Code string
// }

// func scanWorker(id int, snip_chan <-chan Snippet, wg *sync.WaitGroup) {
// 	for snip := range snip_chan {
// 		fmt.Printf("Worker %d scanning Snippet %d\n", id, snip.ID)
// 		time.Sleep(time.Second)
// 		wg.Done()
// 	}
// }

// func main() {
// 	var snippets []Snippet = []Snippet{
// 		{ID: 1, Code: "hello"},
// 		{ID: 2, Code: "hello"},
// 		{ID: 3, Code: "hello"},
// 		{ID: 4, Code: "hello"},
// 		{ID: 5, Code: "hello"},
// 		{ID: 6, Code: "hello"},
// 		{ID: 7, Code: "hello"},
// 	}
// 	var wg sync.WaitGroup
// 	wg.Add(len(snippets))

// 	snip_channel := make(chan Snippet)

// 	for w := 1; w <= 3; w++ {
// 		go scanWorker(w, snip_channel, &wg)
// 	}

// 	for _, snipp := range snippets {
// 		fmt.Printf("were sending %d through the chanel\n", snipp.ID)
// 		snip_channel <- snipp
// 	}
// 	close(snip_channel)
// 	wg.Wait()
// 	fmt.Printf("All done we got it\n")

// }
