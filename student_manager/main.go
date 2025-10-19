package main

type Student struct {
	Name  string
	Age   int
	Grade float64
}

func InputStudent(student ...Student) []Student {
	var ListStudents []Student
	ListStudents = append(ListStudents, student...)
	return ListStudents
}

// func main() {
// 	var Students []Student

// 	student1 := Student{"alma", 20, 50}
// 	student2 := Student{"ibu", 30, 90}
// 	student3 := Student{"ayah", 40, 74}
// 	student4 := Student{"ayah2", 40, 73}

// 	Students = InputStudent(student1, student2, student3, student4)

// 	gradeCount := make(map[string]int)
// 	gradeCount["A"] = 0
// 	gradeCount["B"] = 0
// 	gradeCount["C"] = 0

// 	for _, student := range Students {
// 		if student.Grade >= 80 {
// 			gradeCount["A"] += 1
// 		} else if student.Grade >= 70 {
// 			gradeCount["B"] += 1
// 		} else {
// 			gradeCount["C"] += 1
// 		}
// 	}
// 	fmt.Printf("Jumlah grade A = %v , grade B = %v , grade C = %v", gradeCount["A"], gradeCount["B"], gradeCount["C"])
// }
