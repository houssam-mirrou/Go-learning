// package main

// import (
// 	"fmt"
// 	"os"
// )

// func add(a int, b int) int {
// 	return a + b
// }

// type Submission struct {
// 	Id       int
// 	Language string
// 	code     string
// }

// func print_submission(sub Submission) {
// 	fmt.Printf("the id of the submission is %v \nThe language is : %v\nAnd the code is: %v", sub.Id, sub.Language, sub.code)
// }

// func print_file_content(name_of_file string) (Submission, error) {
// 	file, err := os.Open(name_of_file)
// 	if err != nil {
// 		return Submission{}, err
// 	}
// 	defer file.Close()
// 	var sub Submission
// 	_, err = fmt.Fscan(file, &sub.Id, &sub.Language, &sub.code)
// 	if err != nil {
// 		return Submission{}, err
// 	}
// 	return sub, err
// }

// func main() {
// 	//exerice 1
// 	fmt.Printf("%v\n", add(2, 5))
// 	//exercice 2
// 	var sub Submission
// 	sub.Id = 0
// 	sub.Language = "Python"
// 	sub.code = "print('Hello World!!')"
// 	print_submission(sub)
// 	new_sub, err := print_file_content("file.txt")
// 	fmt.Println(err)
// 	if err == nil {
// 		fmt.Println("hello there")
// 		print_submission(new_sub)
// 	}

// }
