// package main

// import (
// 	"fmt"
// 	"os"
// )

// type Submission struct {
// 	ID        int    `json:"id"`
// 	UserID    int    `json:"user_id"`
// 	ProblemID int    `json:"problem_id"`
// 	Language  string `json:"language"`
// 	Code      string `json:"code"`
// 	TimeLimit int    `json:"time_limit"`
// }

// func (submission Submission) Summary() string {
// 	return fmt.Sprintf("Submission #%d in %s for problem %d with time limit %dms",
// 		submission.ID, submission.Language, submission.ProblemID, submission.TimeLimit)
// }

// type Character struct {
// 	Name    string `json:"name"`
// 	Level   int    `json:"level"`
// 	Class   string `json:"class"`
// 	HP      int    `json:"hp"`
// 	IsAlive bool   `json:"is_alive"`
// }

// func (c Character) LifeStatus() string {
// 	if c.IsAlive {
// 		return "Alive"
// 	} else {
// 		return "Dead"
// 	}
// }

// func (c Character) Status() string {
// 	return fmt.Sprintf("%s (%s) - Level %d with %d HP is %s",
// 		c.Name, c.Class, c.Level, c.HP, c.LifeStatus())
// }

// func main() {
// 	// data := `{
// 	// 	"id": 45,
// 	// 	"user_id": 7,
// 	// 	"problem_id": 2,
// 	// 	"language": "python",
// 	// 	"code": "print(input())",
// 	// 	"time_limit": 1000
// 	// 	}`
// 	// character_data := `{
// 	// 	"name": "Arthas",
// 	// 	"level": 10,
// 	// 	"class": "Paladin",
// 	// 	"hp": 350,
// 	// 	"is_alive": true
// 	// 	}`
// 	// var submission Submission
// 	// err := json.Unmarshal([]byte(data), &submission)
// 	// if err != nil {
// 	// 	fmt.Println("Error parsing JSON:", err)
// 	// 	return
// 	// } else {
// 	// 	fmt.Printf("%+s \n", submission.Summary())
// 	// }

// 	// var character Character
// 	// car_err := json.Unmarshal([]byte(character_data), &character)
// 	// if car_err != nil {
// 	// 	fmt.Println("Error parsing JSON:", car_err)
// 	// 	return
// 	// } else {
// 	// 	fmt.Printf("%s\n", character.Status())
// 	// }

// 	file, err := os.OpenFile("text.txt", os.O_RDWR|os.O_CREATE, 0644)

// 	if err != nil {
// 		fmt.Println("Error while loading the file", err)
// 		return
// 	} else {
// 		_, err = file.Write([]byte("Go is powering my judge system."))
// 		if err != nil {
// 			fmt.Println("Write error:", err)
// 			return
// 		}
// 	}

// 	defer file.Close()
// }
