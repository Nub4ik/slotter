package main

import (
	"fmt"
	"strconv"
)

type Slot struct {
	Time   string
	Client string
}

var slots []Slot

func main() {
	fmt.Println("Как тебя зовут?")

	var name string
	fmt.Scan(&name)

	fmt.Printf("Привет, %s! Я Slotter, веду твое расписание\n", name)
	fmt.Println("Команды: add, book, cancel, move, list, free, exit")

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
		case "book":
			var t, client string
			fmt.Scan(&t, &client)
			book(t, client)
		case "cancel":
			var t string
			fmt.Scan(&t)
			cancel(t)
		case "free":
			free()
		case "move":
			var from, to string
			fmt.Scan(&from, &to)
			move(from, to)
		default:
			fmt.Println("Нет такой команды: " + cmd)
		}
	}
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
		if s.Client == "" {
			fmt.Println(s.Time + " свободно")
		} else {
			fmt.Println(s.Time + " " + s.Client)
		}
	}
}

func book(t, client string) {
	if !validTime(t) {
		return
	}

	i := find(t)
	if i == -1 {
		fmt.Printf("Слота %s нет\n", t)
		return
	}

	if slots[i].Client != "" {
		fmt.Printf("Слот %s уже занят\n", t)
		return
	}

	slots[i].Client = client
	fmt.Printf("Записал на %s: %s\n", t, client)
}

func cancel(t string) {
	if !validTime(t) {
		return
	}

	i := find(t)
	if i == -1 {
		fmt.Printf("Слота %s нет\n", t)
		return
	}

	if slots[i].Client == "" {
		fmt.Printf("На %s никто не записан\n", t)
		return
	}

	client := slots[i].Client
	slots[i].Client = ""
	fmt.Printf("Отменил запись на %s: %s\n", t, client)
}

func free() {
	if len(slots) == 0 {
		fmt.Println("Слотов пока нет")
		return
	}

	count := 0
	for _, s := range slots {
		if s.Client == "" {
			count++
		}
	}

	fmt.Printf("Свободно %d из %d\n", count, len(slots))
}

func move(from, to string) {
	if !validTime(from) || !validTime(to) {
		return
	}

	indexSlotFrom := find(from)
	if indexSlotFrom == -1 {
		fmt.Printf("Слота %s нет\n", from)
		return
	}
	if slots[indexSlotFrom].Client == "" {
		fmt.Printf("На %s никто не записан\n", from)
		return
	}

	indexSlotTo := find(to)
	if indexSlotTo == -1 {
		fmt.Printf("Слота %s нет\n", to)
		return
	}
	if slots[indexSlotTo].Client != "" {
		fmt.Printf("Слот %s уже занят\n", to)
		return
	}

	slots[indexSlotTo].Client = slots[indexSlotFrom].Client
	slots[indexSlotFrom].Client = ""
	fmt.Printf("Перенес на %s: %s (было %s)\n", to, slots[indexSlotTo].Client, from)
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
