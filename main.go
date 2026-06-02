package main

import (
	"fmt"
)

func setGrade(grades [5]int, index int, score int) [5]int {

	if score > 10 {
		fmt.Printf("Ошибка: оценка %d выше 10 баллов и не будет засчитана.\n", score)
		return grades
	}

	if index < 0 || index >= len(grades) {
		fmt.Printf("Ошибка: неверный индекс %d.\n", index)
		return grades
	}

	grades[index] = score
	return grades
}

func printStatistics(grades [5]int) {
	sum := 0
	for _, score := range grades {
		sum += score
	}

	average := float64(sum) / float64(len(grades))

	fmt.Printf("Оценки студента: %v\n", grades)
	fmt.Printf("Сумма оценок: %d\n", sum)
	fmt.Printf("Средняя оценка: %.1f\n", average)
}

func main() {

	studentGrades := [5]int{}

	studentGrades = setGrade(studentGrades, 0, 5)
	studentGrades = setGrade(studentGrades, 1, 4)
	studentGrades = setGrade(studentGrades, 2, 3)
	studentGrades = setGrade(studentGrades, 3, 5)
	studentGrades = setGrade(studentGrades, 4, 4)

	printStatistics(studentGrades)
}
