// package main

// import "fmt"

// func sumPart(nums []int, i int, ch chan int) {
// 	ch <- nums[i]
// }

// func sumPart2(nums []int, ch chan int) {
// 	sum := 0
// 	for _, val := range nums {
// 		sum += val
// 	}
// 	ch <- sum
// }

// func main() {
// 	numbers := []int{2, 4, 6, 8, 10, 12}

// 	ch := make(chan int)

// 	mid := len(numbers) / 2

// 	sum := 0

// 	for i := 0; i < mid; i++ {
// 		go sumPart(numbers, i, ch)
// 	}

// 	for i := 0; i < mid; i++ {
// 		sum += <-ch
// 	}

// 	for i := mid; i < len(numbers); i++ {
// 		go sumPart(numbers, i, ch)
// 	}

// 	for i := mid; i < len(numbers); i++ {
// 		sum += <-ch
// 	}

// 	var slice1 []int = numbers[0:mid]
// 	var slice2 []int = numbers[mid:len(numbers)]

// 	somme := 0
// 	go sumPart2(slice1, ch)
// 	go sumPart2(slice2, ch)

// 	somme += <-ch
// 	somme += <-ch

// 	fmt.Printf("%d\n", sum)
// 	fmt.Printf("%d\n", somme)
// 	fmt.Printf("hello there")
// }
