package rabbitmq

import (
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

func ConnectRabbitMQ() (*amqp.Connection, *amqp.Channel, error) {
	rabbitmqURL := os.Getenv("RABBITMQ_URL")

	conn, err := amqp.Dial(rabbitmqURL)
	if err != nil {
		return nil, nil, err
	}
	//defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return nil, nil, err
	}
	//defer ch.Close()

	return conn, ch, nil
}
