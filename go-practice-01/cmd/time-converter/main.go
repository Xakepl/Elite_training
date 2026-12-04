package main

import (
	"fmt"
)

func main() {
	fmt.Print("============================================ \n")
	fmt.Print("TIME-CONVERTER\n")
	fmt.Print("============================================\n")
	//Базовые вычисления
	seconds := 0
	fmt.Printf("Введите секунды: ")
	fmt.Scan(&seconds)
	if seconds < 0 {
		fmt.Print("Ошибка: отрицательное число\n")
		return
	} else if seconds > 86400 {
		fmt.Print("Ошибка: отрицательное число или число больше 86400\n")
		return
	} else if _, err := fmt.Scan(&seconds); err != nil {
		fmt.Println("Ошибка: введите целое число!")
		return
	}
	fmt.Printf("%v:%v:%v", seconds/3600, (seconds%3600)/60, seconds%60)
}
