package main

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
)

type MessageBody struct {
	Type        string `json:"type"`
	ID          int64  `json:"msg_id,omitempty"`
	GeneratedID string `json:"id,omitempty"`
	InReplyTo   int64  `json:"in_reply_to"`
	NodeID      string `json:"node_id,omitempty"`
}

type Message struct {
	Source      string      `json:"src"`
	Destination string      `json:"dest"`
	Body        MessageBody `json:"body"`
}

var (
	currNodeName string
	bootID       string = rand.Text()
	MsgCounter   int64  = 1
	IDCounter    int64  = 1
)

func Init(nodeID, client string, clientMessageID int64) Message {
	currNodeName = nodeID

	reply := Message{
		Source:      currNodeName,
		Destination: client,
		Body: MessageBody{
			Type:      "init_ok",
			InReplyTo: clientMessageID,
		},
	}

	return reply
}

func Generate(client string, clientMessageID int64) Message {
	reply := Message{
		Source:      currNodeName,
		Destination: client,
		Body: MessageBody{
			ID:          MsgCounter,
			Type:        "generate_ok",
			GeneratedID: fmt.Sprintf("%s_%s_%d", currNodeName, bootID, IDCounter),
			InReplyTo:   clientMessageID,
		},
	}

	MsgCounter++
	IDCounter++

	return reply
}

func handleInput(rawMsg string) {
	var clientMsg Message

	err := json.Unmarshal([]byte(rawMsg), &clientMsg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error umarshalling input %q : %v", rawMsg, err)
		return
	}

	var reply Message

	if clientMsg.Body.Type == "init" {
		reply = Init(clientMsg.Body.NodeID, clientMsg.Source, clientMsg.Body.ID)
	} else if clientMsg.Body.Type == "generate" {
		reply = Generate(clientMsg.Source, clientMsg.Body.ID)
	}

	jsonBytes, err := json.Marshal(reply)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshalling reply")
		return
	}

	fmt.Println(string(jsonBytes))
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		input := scanner.Text()
		handleInput(input)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading from os.StdIn")
	}
}
