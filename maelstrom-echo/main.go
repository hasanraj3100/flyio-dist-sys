package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

var msgIDCounter int64 = 1

type MessageBody struct {
	ID        int64  `json:"msg_id,omitempty"`
	MsgType   string `json:"type"`
	InReplyTo int64  `json:"in_reply_to,omitempty"`
	Echo      string `json:"echo,omitempty"`
}

type Message struct {
	Source      string      `json:"src"`
	Destination string      `json:"dest"`
	Body        MessageBody `json:"body"`
}

func handleMessage(rawMsg string) {
	var msg Message

	err := json.Unmarshal([]byte(rawMsg), &msg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error unmarshalling message %q: %v\n", rawMsg, err)
		return
	}

	reply := Message{}

	reply.Source = msg.Destination
	reply.Destination = msg.Source

	if msg.Body.MsgType == "init" {
		reply.Body.MsgType = "init_ok"
	} else {
		reply.Body.MsgType = "echo_ok"
	}
	reply.Body.ID = msgIDCounter
	msgIDCounter++
	reply.Body.InReplyTo = msg.Body.ID
	reply.Body.Echo = msg.Body.Echo

	jsonReply, err := json.Marshal(reply)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error marshalling reply: %v\n", err)
		return
	}

	fmt.Println(string(jsonReply))
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		input := scanner.Text()
		handleMessage(input)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "scanner error:", err)
		return
	}
}
