package main

import "fmt"

func main() {
	var command string

	for {
		_, err := fmt.Scanln(&command)
		if err != nil {
			fmt.Println(err)
			break
		} else if command == "exit" {
			break
		} else if command == "help" {
			fmt.Println("help - show help")
			fmt.Println("ping - ping the server")
			fmt.Println("exit - exit the program")
		} else if command == "ping" {
			fmt.Println("pong")
		} else {
			fmt.Println("Unknown command")
		}
	}
}
