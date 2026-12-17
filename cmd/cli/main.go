package main

import (
	"github.com/Domore-kr/todo-service-Go/internal/handler"
	"github.com/Domore-kr/todo-service-Go/internal/scanner"
)

func main() {
	h := handler.NewHandler()
	scanner.Run(h)
}
