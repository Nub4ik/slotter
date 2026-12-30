package main

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"slotter/internal/schedule"
)

var messages = map[error]string{
	schedule.ErrBadTime:  "Неверное время: %s",
	schedule.ErrExists:   "Слот %s уже есть",
	schedule.ErrNotFound: "Слота %s нет",
	schedule.ErrNoClient: "На %s никто не записан",
	schedule.ErrTaken:    "Слот %s уже занят",
}

func report(err error) {
	var te *schedule.TimeError
	if errors.As(err, &te) {
		if format, ok := messages[te.Err]; ok {
			fmt.Printf(format+"\n", te.Time)
			return
		}
	}
	fmt.Println("Ошибка:", err)
}

func main() {
	s, err := schedule.New(schedule.FileStorage{Path: "slots.json"})
	if err != nil {
		fmt.Println("Не смог открыть расписание:", err)
		return
	}

	fmt.Println("Как тебя зовут?")

	var name string
	fmt.Scan(&name)

	fmt.Printf("Привет, %s! Я Slotter, веду твое расписание\n", name)
	fmt.Println("Команды: add, book, cancel, move, list, free, next, fill, exit")

	remindChan := make(chan struct{})
	go remind(s, remindChan)
	defer close(remindChan)

	for {
		var cmd string
		fmt.Scan(&cmd)

		if cmd == "exit" {
			fmt.Println("До встречи, " + name)
			break
		}

		switch cmd {
		case "add":
			var t string
			fmt.Scan(&t)
			if err := s.Add(t); err != nil {
				report(err)
				continue
			}
			fmt.Printf("Слот %s добавлен\n", t)
		case "book":
			var t, client string
			fmt.Scan(&t, &client)
			if err := s.Book(t, client); err != nil {
				report(err)
				continue
			}
			fmt.Printf("Записал на %s: %s\n", t, client)
		case "cancel":
			var t string
			fmt.Scan(&t)
			clientName, err := s.Cancel(t)
			if err != nil {
				report(err)
				continue
			}
			fmt.Printf("Отменил запись на %s: %s\n", t, clientName)
		case "move":
			var from, to string
			fmt.Scan(&from, &to)
			clientName, err := s.Move(from, to)
			if err != nil {
				report(err)
				continue
			}
			fmt.Printf("Перенес на %s: %s (было %s)\n", to, clientName, from)
		case "list":
			slots := s.List()
			if len(slots) == 0 {
				fmt.Println("Слотов пока нет")
			}
			for _, sl := range slots {
				if sl.Client == "" {
					fmt.Println(sl.Time + " свободно")
				} else {
					fmt.Println(sl.Time + " " + sl.Client)
				}
			}
		case "free":
			free, total := s.Free()
			if total == 0 {
				fmt.Println("Слотов пока нет")
				continue
			}
			fmt.Println("Свободно: " + strconv.Itoa(free) + " из " + strconv.Itoa(total))
		case "next":
			var t string
			fmt.Scan(&t)
			timeNext, err := s.Next(t)
			if errors.Is(err, schedule.ErrNotFound) {
				fmt.Printf("После %s свободных слотов нет\n", t)
				continue
			}
			if err != nil {
				report(err)
				continue
			}
			fmt.Printf("Ближайший свободный: %s\n", timeNext)
		case "fill":
			var from, to, step string
			fmt.Scan(&from, &to, &step)

			added, err := s.Fill(from, to, step)
			if err != nil {
				switch {
				case errors.Is(err, schedule.ErrBadRange):
					fmt.Println("Начало должно быть раньше конца")
				case errors.Is(err, schedule.ErrBadStep):
					fmt.Printf("Неверный шаг: %s\n", step)
				default:
					report(err)
				}
				continue
			}
			fmt.Printf("Добавлено слотов: %d\n", added)
		default:
			fmt.Println("Нет такой команды: " + cmd)
		}
	}
}

func remind(s *schedule.Schedule, remindChan chan struct{}) {
	sent := map[string]bool{}
	ticker := time.NewTicker(10 * time.Second)

	defer ticker.Stop()

	for {
		select {
		case <-remindChan:
			return
		case <-ticker.C:
			now := time.Now()
			for _, slot := range s.Upcoming(now.Hour()*60+now.Minute(), 30) {
				key := slot.Time + "_" + slot.Client
				if !sent[key] {
					sent[key] = true
					fmt.Printf("Напоминание: в %s придет %s\n", slot.Time, slot.Client)
				}
			}
		}
	}
}
