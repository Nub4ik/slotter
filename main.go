package main

import "fmt"

func main() {
	fmt.Println("Как тебя зовут?")

	var name string
	fmt.Scan(&name)

	fmt.Printf("Привет, %s! Я Slotter, веду твое расписание\n", name)
	fmt.Println("Команды: add, book, cancel, move, list, tree, exit")

	for {
		var cmd string
		fmt.Scan(&cmd)

		if cmd == "exit" {
			fmt.Println("До встречи, " + name)
			break
		}

		fmt.Println("Нет такой команды: " + cmd)
	}
}
