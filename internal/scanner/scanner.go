package scanner

import (
	"fmt"

	"github.com/Domore-kr/todo-service-Go/internal/handler"
)

func Run(h *handler.Handler) {
	var cmd string

Loop:
	for {
		_, err := fmt.Scanln(&cmd)
		if err != nil {
			panic(err)
		}

		h.AddMessage(cmd)
		h.Handle(cmd)
		if h.ShouldExit() {
			break Loop
		}
	}
}
