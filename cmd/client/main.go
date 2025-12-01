package main

import (
	"fmt"

	"github.com/bootdotdev/learn-pub-sub-starter/internal/gamelogic"
	"github.com/bootdotdev/learn-pub-sub-starter/internal/pubsub"
	"github.com/bootdotdev/learn-pub-sub-starter/internal/routing"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	fmt.Println("Starting Peril client...")
	const mqUrl = "amqp://guest:guest@localhost:5672/"

	mqconn, err := amqp.Dial(mqUrl)
	if err != nil {
		fmt.Printf("couldn't connect to mq broker at: %s error: %v", mqUrl, err)
	}
	defer mqconn.Close()
	fmt.Println("Connected to MQ broker")

	username, err := gamelogic.ClientWelcome()
	if err != nil {
		fmt.Printf("didn't get that. error: %v", err)
	}

	qName := fmt.Sprintf("%s%s%s", routing.PauseKey, ".", username)

	fmt.Println("Declaring and Binding new queue to connection")
	ch, _, err := pubsub.DeclareAndBind(mqconn, routing.ExchangePerilDirect, qName, routing.PauseKey, 1)
	if err != nil {
		fmt.Printf("could not declare and bind")
	}

	msg, _ := ch.Consume("none", "none", false, false, false, false, nil)

	for m := range msg {
		fmt.Printf("new message: %s", m)
	}
}
