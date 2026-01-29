// package main

// import (
// 	"fmt"
// 	"strings"
// )

// func main() {
// 	// //Exercice 1 : Defining the Container
// 	// var image_name string = "Python"
// 	// var image_memory int = 512
// 	// var image_priv bool = true
// 	// fmt.Printf("Name : %v \nMemory : %v mb\nPrivelage : %v\n", image_name, image_memory, image_priv)
// 	// //Exercice 2 :The Zero Value Check
// 	// var exitCode int
// 	// fmt.Printf("exitCode : %v\n", exitCode)

// 	//Exercise 3: The Strict Compiler
// 	// tempFile := "/tmp/code_exec.go"

// 	// //Exercice 4: The Code Payload
// 	// userCode := `
// 	// def hello():
// 	// 	print("Hello from Docker")
// 	// hello()
// 	// `
// 	// code := fmt.Sprintf("%s\n", strings.TrimSpace(userCode))
// 	// fmt.Printf("%s", code)

// 	// //Exercise 5 : The Command Builder
// 	// lang := "python"

// 	// memory := 256

// 	// filename := "main.py"

// 	// dockerCommend := fmt.Sprintf("docker run --memory %dm --name %s_runner %s:alpine %s %s", memory, lang, lang, lang, filename)
// 	// fmt.Printf("%s\n", dockerCommend)

// 	// //Exercise 6 : Cleaning Input
// 	// rawInput := " sudo rm -rf / "
// 	// cleaninput := strings.TrimSpace(rawInput)
// 	// fmt.Printf("%s", cleaninput)

// 	// Exercise 7 : The Command Stack
// 	// var commandStack []string
// 	// commandStack = append(commandStack, "docker")
// 	// commandStack = append(commandStack, "ps")
// 	// // for i := 0; i < len(commandStack); i++ {
// 	// // 	fmt.Printf("%s\n", commandStack[i])
// 	// // }
// 	// fmt.Println(commandStack)
// 	// // Exercise 8 : Dynamic Argument Builder
// 	// baseCommand := []string{"docker", "run"}
// 	// image := "postgres:14"
// 	// port := "-p 5432:5432"
// 	// port_slice := strings.Split(port, " ")
// 	// baseCommand = append(baseCommand, image)
// 	// // for i := 0; i < len(port_slice); i++ {
// 	// // 	baseCommand = append(baseCommand, port_slice[i])
// 	// // }
// 	// baseCommand = append(baseCommand, port_slice...)
// 	// fmt.Printf("%s\n", baseCommand)

// 	// // Exercise 9 : Inspecting the "Parts"
// 	// cmd := []string{"go", "run", "main.go"}
// 	// fmt.Printf("%s the lenght of the slice is : %d\n", cmd[1], len(cmd))

// 	// // Exercise 10 : Resource Checker
// 	// requestedMemory := 2048
// 	// if localmem := 1024; requestedMemory > localmem {
// 	// 	fmt.Printf("High resource container\n")
// 	// } else if localmem == requestedMemory {
// 	// 	fmt.Printf("Standard container\n")
// 	// } else {
// 	// 	fmt.Printf("Low resource container\n")
// 	// }

// 	// // Exercise 11 : Argument Validator (Using range)
// 	// inputs := []string{"python", "main.py", "sudo", "rm"}
// 	// for i, v := range inputs {
// 	// 	if v == "sudo" {
// 	// 		fmt.Printf("Security Alert: Blocked!\n")
// 	// 	} else {
// 	// 		fmt.Printf("inputs[%d] = %s\n", i, v)
// 	// 	}
// 	// }

// 	// // Exercise 12 : The "One-Liner" Check
// 	// if maxRetries := 0; maxRetries > 0 {
// 	// 	fmt.Printf("Retrying connection")
// 	// } else {
// 	// 	maxRetries++
// 	// }

// 	// Exercise 13 : The Cleaner
// 	fmt.Printf("%s\n", cleanImageName("    ubuntu    "))

// 	// Exercise 14 : The Multi-Return
// 	mb, kb := convertMB(2)
// 	fmt.Printf("%d mb %d kb\n", mb, kb)

// 	// Exercise 15 : The "Mock" Executor
// 	var output, err string
// 	output, err = executeCommand("ls")
// 	fmt.Printf("%s %s \n", output, err)

// 	output, err = executeCommand("pwd")
// 	fmt.Printf("%s %s \n", output, err)

// }

// // Exercise 13 : The Cleaner

// func cleanImageName(name string) string {
// 	return strings.TrimSpace(name)
// }

// // Exercise 14 : The Multi-Return
// func convertMB(gb int) (int, int) {
// 	return gb * 1024, gb * 1024 * 1024
// }

// // Exercise 15 : The "Mock" Executor
// func executeCommand(cmd string) (string, string) {
// 	if cmd == "ls" {
// 		return "file1.txt file2.txt", ""
// 	} else {
// 		return "", "Command not found"
// 	}
// }
