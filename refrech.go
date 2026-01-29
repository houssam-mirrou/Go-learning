// package main

// import "fmt"

// type Submission struct {
// 	ID        int
// 	UserID    int
// 	ProblemID int
// 	Language  string
// 	Status    string
// }

// func add_submission(sub *[]Submission, submission Submission) {
// 	*sub = append(*sub, submission)
// }

// func (sub Submission) PrintSingleSubmission() {
// 	fmt.Printf("Submission #%d by User %d on Problem %d → %s\n", sub.ID, sub.UserID, sub.ProblemID, sub.Status)
// }

// func PrintSubmissionSlices(sub []Submission) {
// 	var i int
// 	for i = 0; i < len(sub); i++ {
// 		sub[i].PrintSingleSubmission()
// 	}
// }

// func CountByStatus(subs []Submission, status string) int {
// 	cpt := 0
// 	for i := 0; i < len(subs); i++ {
// 		if subs[i].Status == status {
// 			cpt++
// 		}
// 	}
// 	return cpt
// }

// func SubmissionsByUser(subs []Submission, userID int) []Submission {
// 	var submissions []Submission
// 	for _, sub := range subs {
// 		if sub.UserID == userID {
// 			submissions = append(submissions, sub)
// 		}
// 	}
// 	return submissions
// }

// func main() {
// 	var table []Submission
// 	var sub1 = Submission{
// 		ID:        0,
// 		UserID:    0,
// 		ProblemID: 50,
// 		Language:  "python",
// 		Status:    "Accepted",
// 	}

// 	sub1.PrintSingleSubmission()

// 	var sub2 = Submission{
// 		ID:        1,
// 		UserID:    1,
// 		ProblemID: 50,
// 		Language:  "python",
// 		Status:    "Wrong Answer",
// 	}
// 	var sub3 = Submission{
// 		ID:        2,
// 		UserID:    2,
// 		ProblemID: 12,
// 		Language:  "c++",
// 		Status:    "Pending",
// 	}
// 	var sub4 = Submission{
// 		ID:        3,
// 		UserID:    3,
// 		ProblemID: 30,
// 		Language:  "java",
// 		Status:    "Pending",
// 	}
// 	// table = append(table, sub1, sub2, sub3, sub4)
// 	add_submission(&table, sub1)
// 	add_submission(&table, sub2)
// 	add_submission(&table, sub3)
// 	add_submission(&table, sub4)
// 	PrintSubmissionSlices(table)

// }
