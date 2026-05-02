package main

import (
	f "fmt"
	"math/rand"
)

func main() {
	secretNumber := rand.Intn(100) + 1 // число от 1 до 100
	flag := false

	f.Println("Привет! \n Это игра угадай число  \n Тебе предстоит угадать число от 0 до 100 ")

	for flag == false {
		f.Print("Введи целое число: ")
		var a int
		f.Scan(&a)
		if a == secretNumber {
			f.Println("Ты выйграл!")
			flag = true
		}

		if a > secretNumber {
			f.Println("Твое число больше загаданного")
		}
		if a < secretNumber {
			f.Println("Твое число меньше загаданного")
		}

	}

}
