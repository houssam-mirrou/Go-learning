// package main

// import (
// 	"fmt"
// 	"strings"
// 	"sync"
// 	"time"
// )

// type Submission struct {
// 	Id   int
// 	Code string
// }

// func print_sub(sub Submission) {
// 	fmt.Printf("id: %d code: %s\n", sub.Id, sub.Code)
// }

// func evaluate_sub(sub Submission) {
// 	if strings.HasPrefix(sub.Code, "print") {
// 		fmt.Println("the code is fine")
// 	} else {
// 		fmt.Println("there's a problem in the code")
// 	}
// }

// type TestCase struct {
// 	ID       int
// 	Input    int
// 	Expected int
// }

// func RunTest(tc TestCase) bool {
// 	fmt.Printf("Test ID #%d with %d and expected %d is runing.\n", tc.ID, tc.Input, tc.Expected)
// 	time.Sleep(time.Second * 1)
// 	result := tc.Input * 2
// 	if result == tc.Expected {
// 		return true
// 	}
// 	return false
// }

// func main() {
// 	// var group_go_routine sync.WaitGroup

// 	// var subs []Submission = []Submission{{
// 	// 	Id:   0,
// 	// 	Code: "Hello",
// 	// }, {
// 	// 	Id:   1,
// 	// 	Code: "print heyy",
// 	// }, {
// 	// 	Id:   3,
// 	// 	Code: "print said",
// 	// }}

// 	// for _, sub := range subs {
// 	// 	group_go_routine.Go(func() {
// 	// 		go evaluate_sub(sub)
// 	// 	})
// 	// }
// 	// group_go_routine.Wait()

// 	// // group_go_routine.Go(func() {
// 	// // 	for _, sub := range subs {
// 	// // 		go evaluate_sub(sub)
// 	// // 	}
// 	// // })
// 	// // group_go_routine.Wait()
// 	// fmt.Printf("done\n")

// 	tests := []TestCase{
// 		{ID: 1, Input: 2, Expected: 4},
// 		{ID: 2, Input: 5, Expected: 10},
// 		{ID: 3, Input: 3, Expected: 5}, // this one should FAIL
// 	}

// 	var wait_group sync.WaitGroup
// 	var mutex_group sync.Mutex
// 	passed := 0
// 	var indexes []int
// 	for index, test := range tests {
// 		wait_group.Add(1)
// 		go func(tc TestCase, index int) {
// 			defer wait_group.Done()

// 			if RunTest(tc) {
// 				mutex_group.Lock()
// 				passed++
// 				mutex_group.Unlock()
// 			} else {
// 				mutex_group.Lock()
// 				indexes = append(indexes, index)
// 				mutex_group.Unlock()
// 			}
// 		}(test, index)
// 	}

// 	wait_group.Wait()

// 	if passed == len(tests) {
// 		fmt.Printf("%d/%d test cases passed\nWell done!!\n", passed, len(tests))
// 	} else {
// 		fmt.Printf("%d/%d test cases passed\n", passed, len(tests))
// 		fmt.Printf("Failed test indexes: %v\n", indexes)
// 	}
// }
