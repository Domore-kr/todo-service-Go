package handler

import (
	"fmt"
	"slices"
	"time"

	"github.com/Domore-kr/todo-service-Go/internal/message"
)

type Handler struct {
	commands   map[string]string
	messages   []message.Message
	shouldExit bool
	handlers   map[string]CommandHandler
}

type CommandHandler func()

func NewHandler() *Handler {
	h := &Handler{
		commands: map[string]string{
			"help":    "Показать доступные команды",
			"ping":    "Пингануть сервер",
			"exit":    "Выйти из программы",
			"history": "Показать историю запросов",
			"time":    "Показать время",
			"count":   "Показать количество запросов",
			"last":    "Показать последний запрос",
			"clear":   "Очистить историю",
			"head":    "Показать первый запрос",
		},
		messages:   make([]message.Message, 0),
		shouldExit: false,
	}
	h.handlers = map[string]CommandHandler{
		"help":    h.Help,
		"ping":    h.Ping,
		"exit":    h.Exit,
		"history": h.History,
		"time":    h.Time,
		"count":   h.Count,
		"last":    h.Last,
		"clear":   h.Clear,
		"head":    h.Head,
	}
	return h
}

func (h *Handler) Help() {
	for command, description := range h.commands {
		fmt.Printf("%s - %s \n", command, description)
	}
}

func (h *Handler) Ping() {
	fmt.Printf("pong \n")
}

func (h *Handler) Exit() {
	h.shouldExit = true
}

func (h *Handler) History() {
	history := slices.Clone(h.messages)
	slices.SortFunc(history, func(a, b message.Message) int {
		return a.SentAt.Compare(b.SentAt)
	})
	for _, msg := range history {
		fmt.Printf("Команда - %s \n Время выполнения команды - %v \n", msg.Payload, msg.SentAt)
	}
}

func (h *Handler) Time() {
	fmt.Printf("Текущее время - %v \n", time.Now())
}

func (h *Handler) Count() {
	fmt.Printf("Количество запросов - %d \n", len(h.messages))
}

func (h *Handler) Last() {

	if len(h.messages) == 0 {
		fmt.Printf("Нет последнего запроса")
		return
	}
	lastMsg := h.messages[len(h.messages)-1]
	fmt.Printf("Последний запрос - %s, %v \n", lastMsg.Payload, lastMsg.SentAt)

}

func (h *Handler) Clear() {
	h.messages = make([]message.Message, 0)
	fmt.Printf("История очищена \n")
}

func (h *Handler) Head() {
	if len(h.messages) == 0 {
		fmt.Printf("Нет первого запроса\n")
		return
	}
	firstMsg := h.messages[0]
	fmt.Printf("Первый запрос - %s, %v\n", firstMsg.Payload, firstMsg.SentAt)
}

func (h *Handler) Handle(cmd string) bool {
	handler, ok := h.handlers[cmd]
	if !ok {
		fmt.Printf("Unknown command %s\n", cmd)
		return false
	}
	handler()
	return true
}

func (h *Handler) AddMessage(cmd string) {
	h.messages = append(h.messages, message.NewMessage(cmd))
}

func (h *Handler) ShouldExit() bool {
	return h.shouldExit
}
