package main

import (
	"fmt"
	"time"
)

type Message struct {
	sentAt  time.Time
	payload string
}

func main() {
	var cmd string
	commands := make(map[string]string)
	commands["help"] = "Показать доступные команды"
	commands["ping"] = "Пингануть сервер"
	commands["exit"] = "Выйти из программы"
	commands["history"] = "Показать историю запросов"
	commands["time"] = "Показать время"
	commands["count"] = "Показать количество запросов"
	commands["last"] = "Показать последний запрос"
	commands["clear"] = "Очистить историю"
	commands["head"] = "Показать первый запрос"
	msgs := make([]Message, 0)

Loop:
	for {
		_, err := fmt.Scanln(&cmd)
		if err != nil {
			fmt.Println(err)
			break Loop
		}
		msgs = append(msgs, Message{sentAt: time.Now(), payload: cmd})
		_, ok := commands[cmd]
		if !ok {
			fmt.Println("Unknown command", cmd)
			continue
		}
		if cmd == "exit" {
			break Loop
		} else if cmd == "help" {
			for command, description := range commands {
				fmt.Println(command, "-", description)
			}
		} else if cmd == "ping" {
			fmt.Println("pong")
		} else if cmd == "history" {
			for _, msg := range msgs[:len(msgs)-1] {
				fmt.Println(msg.sentAt, msg.payload)
			}
		} else if cmd == "time" {
			fmt.Println(time.Now())
		} else if cmd == "count" {
			fmt.Println("Количество запросов -", len(msgs))
		} else if cmd == "last" && len(msgs) > 0 {
			lastMsg := msgs[len(msgs)-1]
			fmt.Println("Последний элемент -", lastMsg.sentAt, lastMsg.payload)
		} else if cmd == "clear" {
			msgs = make([]Message, 0)
			fmt.Println("История очищена")
		} else if cmd == "head" {
			fmt.Println("Первый запрос -", msgs[0].sentAt, msgs[0].payload)
		}
	}
}
