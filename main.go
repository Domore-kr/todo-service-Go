package main

import (
	"fmt"
	"slices"
	"time"
)

type Message struct {
	sentAt  time.Time
	payload string
}

func main() {
	var cmd string
	commands := map[string]string{
		"help":    "Показать доступные команды",
		"ping":    "Пингануть сервер",
		"exit":    "Выйти из программы",
		"history": "Показать историю запросов",
		"time":    "Показать время",
		"count":   "Показать количество запросов",
		"last":    "Показать последний запрос",
		"clear":   "Очистить историю",
		"head":    "Показать первый запрос",
	}
	msgs := make([]Message, 0)

Loop:
	for {
		_, err := fmt.Scanln(&cmd)
		if err != nil {
			panic(err)
			break Loop
		}
		msgs = append(msgs, Message{sentAt: time.Now(), payload: cmd})
		_, ok := commands[cmd]
		if !ok {
			fmt.Println("Unknown command", cmd)
			continue
		}

		switch cmd {
		case "exit":
			break Loop

		case "help":
			for command, description := range commands {
				fmt.Println(command, "-", description)
			}

		case "ping":
			fmt.Println("pong")

		case "history":
			history := append([]Message(nil), msgs[:len(msgs)-1]...)
			slices.SortFunc(history, func(a, b Message) int {
				return a.sentAt.Compare(b.sentAt)
			})
			for _, msg := range history {
				fmt.Println(msg.sentAt, msg.payload)
			}

		case "time":
			fmt.Println(time.Now())

		case "count":
			fmt.Println("Количество запросов -", len(msgs))

		case "last":
			lastMsg := msgs[len(msgs)-1]
			fmt.Println("Последний элемент -", lastMsg.sentAt, lastMsg.payload)

		case "clear":
			msgs = make([]Message, 0)
			fmt.Println("История очищена")

		case "head":
			fmt.Println("Первый запрос -", msgs[0].sentAt, msgs[0].payload)
		}
	}
}
