package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("Как тебя зовут?")

	var name string
	fmt.Scan(&name)

	fmt.Printf("Привет, %s! Я Slotter, веду твое расписание\n", name)
	fmt.Println("Команды: add, book, cancel, move, list, tree, exit")

loop:
	for {
		var cmd string
		fmt.Scan(&cmd)

		switch cmd {
		case "exit":
			fmt.Println("До встречи, " + name)
			break loop
		case "add":
			var t string
			fmt.Scan(&t)
			if minutes(t) == -1 {
				fmt.Println("Неверное время: " + t)
			} else {
				fmt.Printf("Слот %s добавлен\n", t)
			}
		default:
			fmt.Println("Нет такой команды: " + cmd)
		}
	}
}

func minutes(t string) int {
	if len(t) != 5 || t[2] != ':' {
		return -1
	}

	for i, c := range t {
		if i != 2 && (c < '0' || c > '9') {
			return -1
		}
	}

	h, err := strconv.Atoi(t[:2])
	if err != nil {
		return -1
	}

	m, err := strconv.Atoi(t[3:])
	if err != nil {
		return -1
	}

	if h > 23 || m > 59 {
		return -1
	}

	return h*60 + m
}
