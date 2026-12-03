package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slices"
)

type MessageBody struct {
	Type      string              `json:"type"`
	ID        int64               `json:"msg_id,omitempty"`
	InReplyTo int64               `json:"in_reply_to,omitempty"`
	NodeID    string              `json:"node_id,omitempty"`
	Message   *int64              `json:"message,omitempty"`
	Messages  *[]int64            `json:"messages,omitempty"`
	Topology  map[string][]string `json:"topology,omitempty"`
}

type Message struct {
	Source      string      `json:"src"`
	Destination string      `json:"dest"`
	Body        MessageBody `json:"body"`
}

var (
	currNodeName string
	messages     = []int64{}
	topology     map[string][]string
	msgCount     int64 = 1
)

func reply(request Message, body MessageBody) {
	body.InReplyTo = request.Body.ID

	msg := Message{
		Source:      currNodeName,
		Destination: request.Source,
		Body:        body,
	}

	jsonBytes, err := json.Marshal(msg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshalling reply: %v\n", err)
		return
	}

	fmt.Println(string(jsonBytes))
}

func broadcast(body MessageBody) {
	body.Type = "broadcast"
	msg := Message{
		Source: currNodeName,
		Body:   body,
	}

	for _, dest := range topology[currNodeName] {
		msg.Destination = dest
		msg.Body.ID = msgCount

		jsonBytes, err := json.Marshal(msg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error marshalling broadcast message : %v\n", err)
			return
		}

		fmt.Println(string(jsonBytes))
		msgCount++
	}
}

func handleInput(input string) {
	var msg Message

	err := json.Unmarshal([]byte(input), &msg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error unmarshalling input %q: %v\n", input, err)
		return
	}

	switch msg.Body.Type {
	case "init":
		currNodeName = msg.Body.NodeID
		reply(msg, MessageBody{Type: "init_ok"})

	case "broadcast":
		if msg.Body.Message == nil {
			fmt.Fprintf(os.Stderr, "broadcast without a message field: %q\n", input)
			return
		}
		value := *msg.Body.Message

		if slices.Contains(messages, value) {
			return
		}
		messages = append(messages, value)
		broadcast(MessageBody{Message: msg.Body.Message})
		reply(msg, MessageBody{Type: "broadcast_ok"})

	case "read":
		reply(msg, MessageBody{Type: "read_ok", Messages: &messages})

	case "topology":
		topology = msg.Body.Topology
		reply(msg, MessageBody{Type: "topology_ok"})

	default:
		fmt.Fprintf(os.Stderr, "Unknown message type %q\n", msg.Body.Type)
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		handleInput(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning: %v\n", err)
	}
}
