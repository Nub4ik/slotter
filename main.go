package main

import (
	"fmt"
	"strconv"
)

type Slot struct {
	Time string
}

var slots []Slot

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
			add(t)
		case "list":
			list()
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

func add(t string) {
	if !validTime(t) {
		return
	}
	if find(t) != -1 {
		fmt.Printf("Слот %s уже есть\n", t)
		return
	}

	pos := len(slots)
	for i := range slots {
		if minutes(slots[i].Time) > minutes(t) {
			pos = i
			break
		}
	}
	slots = append(slots, Slot{})
	for j := len(slots) - 1; j > pos; j-- {
		slots[j] = slots[j-1]
	}
	slots[pos] = Slot{Time: t}
	fmt.Printf("Слот %s добавлен\n", t)
}

func list() {
	if len(slots) == 0 {
		fmt.Println("Слотов пока нет")
		return
	}
	for _, s := range slots {
		fmt.Println(s.Time + " свободно")
	}
}

func validTime(t string) bool {
	if minutes(t) == -1 {
		fmt.Println("Неверное время: " + t)
		return false
	}
	return true
}

func find(t string) int {
	for i := range slots {
		if slots[i].Time == t {
			return i
		}
	}
	return -1
}
