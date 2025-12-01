package pubsub

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type SimpleQueueType int

const (
	durable SimpleQueueType = iota
	transient
)

func PublishJSON[T any](ch *amqp.Channel, exchange, key string, val T) error {
	json, err := json.Marshal(val)
	if err != nil {
		fmt.Errorf("couldn't marshal JSON values")
	}

	msg := amqp.Publishing{
		ContentType: "application/json",
		Body:        json,
	}
	ch.PublishWithContext(context.Background(), exchange, key, false, false, msg)

	return nil
}

func DeclareAndBind(
	conn *amqp.Connection,
	exchange,
	queueName,
	key string,
	queueType SimpleQueueType,
) (*amqp.Channel, amqp.Queue, error) {
	ch, err := conn.Channel()
	if err != nil {
		fmt.Printf("could not create new channel")
	}
	var durable = false
	var autoDelete = false
	var exclusive = false
	var noWait = false
	if queueType == 0 {
		durable = true
	}
	if queueType == 1 {
		autoDelete = true
		exclusive = true
	}

	fmt.Println("Creating new Queue")
	q, err := ch.QueueDeclare(queueName, durable, autoDelete, exclusive, noWait, nil)
	if err != nil {
		fmt.Printf("queue could not be created")
	}

	fmt.Println("Binding queue to exchange")
	err = ch.QueueBind(queueName, key, exchange, noWait, nil)
	if err != nil {
		fmt.Printf("could not bind queue")
	}

	return ch, q, nil
}
