// package main

// import (
// 	"fmt"
// 	"time"
// )

// type TestCase struct {
// 	ID       int
// 	Input    int
// 	Expected int
// }

// func RunTest(tc TestCase, ch chan bool) {
// 	fmt.Printf("Runing test %d with %d input and %d expected", tc.ID, tc.Input, tc.Expected)
// 	time.Sleep(time.Second * 1)
// 	result := tc.Input * 2
// 	ch <- (result == tc.Expected)
// }

// func main() {
// 	tests := []TestCase{
// 		{1, 2, 4},
// 		{2, 5, 10},
// 		{3, 3, 5}, // fail
// 	}
// 	results := make(chan bool)
// 	passed := 0

// 	for _, test := range tests {
// 		go RunTest(test, results)
// 	}

// 	for i := 0; i < len(tests); i++ {
// 		if <-results {
// 			passed++
// 		}
// 	}

// 	if passed == len(tests) {
// 		fmt.Printf("You passed all the test cases\n")
// 	} else {
// 		fmt.Printf("You passed %d/%d test cases\n", passed, len(tests))
// 	}

// }
