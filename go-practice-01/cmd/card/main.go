package main

import "fmt"

func main() {
	const course = "Бэкенд-разработка на языке Go"
	name := "missX"
	group := "ТЭП-05-26"
	work := "6"
	interest := true
	fmt.Printf("Студент: %s\n", name)
	fmt.Printf("Группа: %s\n", group)
	fmt.Printf("Курс: %s\n", course)
	fmt.Printf("Завершено работ: №%s\n", work)
	fmt.Printf("Интерес к Go: %t\n", interest)
}

//commit name: card
