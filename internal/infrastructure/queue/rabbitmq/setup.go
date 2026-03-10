package rabbitmq

import amqp "github.com/rabbitmq/amqp091-go"

func SetupQueues(ch *amqp.Channel) error {

	// Exchange (direct)
	err := ch.ExchangeDeclare(
		"notifications_exchange",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// DEAD LETTER QUEUE
	_, err = ch.QueueDeclare(
		"notifications_dlq",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	err = ch.QueueBind(
		"notifications_dlq", // queue: name of the queue to bind
		"notifications_dlq", // key: routing key (must match publisher routing key)
		"notifications_exchange",
		false,
		nil,
	)
	if err != nil {
		return err
	}

	// RETRY QUEUE (TTL + DLX back to main queue)
	_, err = ch.QueueDeclare(
		"notifications_retry_queue",
		true,
		false,
		false,
		false,
		amqp.Table{
			"x-message-ttl":             int32(10000), // 10 seconds
			"x-dead-letter-exchange":    "notifications_exchange",
			"x-dead-letter-routing-key": "notifications_queue",
		},
	)
	if err != nil {
		return err
	}

	// MAIN QUEUE
	_, err = ch.QueueDeclare(
		"notifications_queue",
		true,
		false,
		false,
		false,
		amqp.Table{
			"x-dead-letter-exchange":    "notifications_exchange",
			"x-dead-letter-routing-key": "notifications_dlq",
		},
	)
	if err != nil {
		return err
	}

	err = ch.QueueBind(
		"notifications_queue",
		"notifications_queue",
		"notifications_exchange",
		false,
		nil,
	)

	return err
}
