// package main

// import "fmt"

// /*

// type Job struct {
// 	Language string
// 	Code     string
// 	Timeout  int
// }

// func print_job(job Job) {
// 	fmt.Printf("Language : %s\nCode : %s\nTimeout : %d\n*************\n", job.Language, job.Code, job.Timeout)
// }

// // Exercice 17 : Passing Structs to Functions

// func validateJob(job Job) string {
// 	if job.Timeout > 60 {
// 		return "Too long"
// 	}
// 	if job.Code == "" {
// 		return "No code provided!"
// 	}
// 	return "Job Valid"
// }

// // Exercise 18 : Array of Structs
// type Container struct {
// 	Name string
// 	Jobs []Job
// }

// // function that prints container value
// func print_container(container Container) {
// 	fmt.Printf("The container name is : %s\n", container.Name)
// 	for _, value := range container.Jobs {
// 		print_job(value)
// 	}
// }

// func main() {
// 	//Exercise 16: The Job Definition
// 	var currentJob Job = Job{
// 		Language: "Python",
// 		Code:     "print('hello')",
// 		Timeout:  5,
// 	}
// 	print_job(currentJob)

// 	fmt.Printf("%s\n***************\n", validateJob(currentJob))

// 	var secondJob Job = Job{
// 		Language: "C",
// 		Code:     `printf("Hello World !!")`,
// 		Timeout:  2,
// 	}
// 	var cont Container = Container{
// 		Name: "container-1",
// 		Jobs: []Job{currentJob, secondJob},
// 	}
// 	print_container(cont)

// }
// */

// // refactoring the whole code

// type Job struct {
// 	Language string
// 	Code     string
// 	Timeout  int
// }

// type Container struct {
// 	Name   string
// 	Active bool
// 	Jobs   []Job
// }

// // Exercise 20: Create a Method
// func (job Job) print_job() {
// 	fmt.Printf("Language : %s\nCode : %s\nTimeout : %d\n*************\n", job.Language, job.Code, job.Timeout)
// }

// // Exercise 19: Convert to Pointer
// func (job *Job) updateTimeout(newTime int) {
// 	job.Timeout = newTime
// }

// // Exercice 20:
// func (container *Container) print_container() {
// 	fmt.Printf("The container name is : %s\n", container.Name)
// 	for _, value := range container.Jobs {
// 		value.print_job()
// 	}
// }

// func (container *Container) start() {
// 	container.Active = true
// }

// func (container *Container) status() {
// 	if container.Active == true {
// 		fmt.Printf("The container is up and running !!\n")
// 	} else {
// 		fmt.Printf("The container is not running !!\n")
// 	}
// }

// func main() {
// 	var currentJob Job = Job{
// 		Language: "Python",
// 		Code:     "print('hello')",
// 		Timeout:  5,
// 	}

// 	var secondJob Job = Job{
// 		Language: "C",
// 		Code:     `printf("Hello World !!")`,
// 		Timeout:  2,
// 	}

// 	//currentJob.print_job()
// 	//currentJob.updateTimeout(50)
// 	//currentJob.print_job()

// 	var cont Container = Container{
// 		Name:   "container-1",
// 		Active: false,
// 		Jobs:   []Job{currentJob, secondJob},
// 	}
// 	cont.print_container()
// 	cont.status()
// 	cont.start()
// 	cont.status()
// }
