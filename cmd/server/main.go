package main

import (
	"fmt"
	"os"
	"os/signal"

	"github.com/bootdotdev/learn-pub-sub-starter/internal/pubsub"
	"github.com/bootdotdev/learn-pub-sub-starter/internal/routing"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	fmt.Println("Starting Peril server...")

	const mqUrl = "amqp://guest:guest@localhost:5672/"

	mqconn, err := amqp.Dial(mqUrl)
	if err != nil {
		fmt.Errorf("couldn't connect to mq broker at: %s error: %v", mqUrl, err)
	}
	defer mqconn.Close()
	fmt.Println("Connected to MQ broker")

	mqchan, err := mqconn.Channel()
	if err != nil {
		fmt.Errorf("couldn't create new channel: %v", err)
	}
	defer mqchan.Close()
	fmt.Println("Channel created")

	fmt.Println("Publishing message")
	pubsub.PublishJSON(mqchan, routing.ExchangePerilDirect, routing.PauseKey, routing.PlayingState{IsPaused: true})

	// wait for ctrl+c
	fmt.Println("Press Ctrl+C to exit")
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt)
	<-signalChan
	fmt.Println("Shutting down service")
}
