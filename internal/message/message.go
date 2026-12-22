package message

import "time"

type Message struct {
	SentAt  time.Time
	Payload string
}

func NewMessage(cmd string) Message {
	return Message{
		SentAt:  time.Now(),
		Payload: cmd,
	}
}
