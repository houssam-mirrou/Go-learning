package main

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type TestCase struct {
	ID       int
	Input    int
	Expected int
}

func RunTest(tc TestCase) bool {
	fmt.Printf("Test ID #%d with %d and expected %d is runing.\n", tc.ID, tc.Input, tc.Expected)
	time.Sleep(time.Second * 1)
	result := tc.Input * 2
	if result == tc.Expected {
		return true
	}
	return false
}

type Submission struct {
	Id   int
	Code string
}

func print_sub(sub Submission) {
	fmt.Printf("id: %d code: %s\n", sub.Id, sub.Code)
}

func evaluate_sub(sub Submission) {
	if strings.HasPrefix(sub.Code, "print") {
		fmt.Println("the code is fine")
	} else {
		fmt.Println("there's a problem in the code")
	}
}

func main() {
	// var group_go_routine sync.WaitGroup

	// var subs []Submission = []Submission{{
	// 	Id:   0,
	// 	Code: "Hello",
	// }, {
	// 	Id:   1,
	// 	Code: "print heyy",
	// }, {
	// 	Id:   3,
	// 	Code: "print said",
	// }}

	// for _, sub := range subs {
	// 	group_go_routine.Go(func() {
	// 		go evaluate_sub(sub)
	// 	})
	// }
	// group_go_routine.Wait()

	// // group_go_routine.Go(func() {
	// // 	for _, sub := range subs {
	// // 		go evaluate_sub(sub)
	// // 	}
	// // })
	// // group_go_routine.Wait()
	// fmt.Printf("done\n")
	tests := []TestCase{
		{ID: 1, Input: 2, Expected: 4},
		{ID: 2, Input: 5, Expected: 10},
		{ID: 3, Input: 3, Expected: 5}, // this one should FAIL
	}

	var wait_group sync.WaitGroup
	for _, test := range tests {
		wait_group.Add(1)
		go func(tc TestCase) {
			defer wait_group.Done()
			RunTest(tc)
		}(test)
	}
	wait_group.Wait()

	fmt.Println("Done.")
}
