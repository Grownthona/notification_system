package rabbitmq

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"catena/notification-system/internal/domain"
	"catena/notification-system/internal/infrastructure/provider"

	amqp "github.com/rabbitmq/amqp091-go"
)

const MAX_RETRIES = 3

func StartWorkers(ctx context.Context, wg *sync.WaitGroup, db *sql.DB, conn *amqp.Connection, workerCount int) {
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ch, err := conn.Channel()
			if err != nil {
				log.Printf("[Worker %d] channel error: %v", id, err)
				return
			}
			defer ch.Close()

			log.Printf("[Worker %d] started", id)
			if err := StartConsumer(ctx, db, ch); err != nil {
				log.Printf("[Worker %d] error: %v", id, err)
			}
			log.Printf("[Worker %d] stopped", id)
		}(i)
	}
}

func StartConsumer(ctx context.Context, db *sql.DB, ch *amqp.Channel) error {
	if err := ch.Qos(1, 0, false); err != nil {
		return fmt.Errorf("worker QoS error: %w", err)
	}

	msgs, err := ch.Consume(
		"notifications_queue",
		"",
		false, // auto-ack
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to consume: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-msgs:
			if !ok {
				return nil
			}

			var n domain.NotificationMessage
			if err := json.Unmarshal(msg.Body, &n); err != nil {
				log.Printf("Invalid JSON: %v", err)
				msg.Nack(false, false)
				continue
			}

			log.Printf("Processing notification %s (Type: %s)", n.NotificationID, n.Type)

			if err := sendNotification(ctx, n); err != nil {
				handleRetry(ctx, db, ch, msg, n, err)
				continue
			}

			if err := markAsSent(ctx, db, n); err != nil {
				log.Printf("Failed to mark as sent: %v", err)
			}
			msg.Ack(false)
		}
	}
}

func handleRetry(ctx context.Context, db *sql.DB, ch *amqp.Channel, msg amqp.Delivery, n domain.NotificationMessage, sendErr error) {
	var retryCount int32
	err := db.QueryRowContext(ctx, `
		SELECT retry_count FROM notifications WHERE id = ?
	`, n.NotificationID).Scan(&retryCount)
	if err != nil {
		log.Printf("Failed to fetch retry count for %s: %v", n.NotificationID, err)
	}

	if retryCount >= MAX_RETRIES {
		log.Printf("Notification %s reached max retries. Moving to DLQ.", n.NotificationID)

		_, err = db.ExecContext(ctx, `
			UPDATE notifications
			SET status='failed',
				error_message=?
			WHERE id=?
		`, sendErr.Error(), n.NotificationID)
		if err != nil {
			log.Printf("Failed to update notification status to failed: %v", err)
		}

		if err := publishToQueue(ch, "notifications_dlq", msg.Body); err != nil {
			log.Printf("Failed to publish to DLQ: %v", err)
		}
		msg.Ack(false)
		return
	}

	// increment retry
	_, err = db.ExecContext(ctx, `
		UPDATE notifications
		SET retry_count = retry_count + 1,
			status='failed',
			error_message=?
		WHERE id=?
	`, sendErr.Error(), n.NotificationID)
	if err != nil {
		log.Printf("Failed to increment retry count: %v", err)
	}

	log.Printf("Retrying notification %s (Count: %d)", n.NotificationID, retryCount+1)

	if err := publishToRetryQueue(ch, "notifications_retry_queue", msg.Body, retryCount); err != nil {
		log.Printf("Retry publish failed: %v", err)
		msg.Nack(false, true) // requeue original message
		return
	}
	msg.Ack(false)
}

func sendNotification(ctx context.Context, n domain.NotificationMessage) error {
	switch n.Type {
	case "email":
		if err := provider.SendEmail(n.Recipient, n.Subject, n.Message); err != nil {
			return fmt.Errorf("email failed: %w", err)
		}
	case "sms":
		if err := provider.SendSMS(n.Recipient, n.Message); err != nil {
			return fmt.Errorf("sms failed: %w", err)
		}
	default:
		return fmt.Errorf("unsupported notification type: %s", n.Type)
	}
	return nil
}

func publishToQueue(ch *amqp.Channel, queue string, body []byte) error {
	return ch.Publish(
		"",
		queue,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

func publishToRetryQueue(ch *amqp.Channel, queue string, body []byte, retryCount int32) error {
	return ch.Publish(
		"",
		queue,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
			Headers: amqp.Table{
				"x-retry-count": retryCount + 1,
			},
		},
	)
}

func markAsSent(ctx context.Context, db *sql.DB, n domain.NotificationMessage) error {
	_, err := db.ExecContext(ctx, `
		UPDATE notifications
		SET status='sent',
			sent_at=?
		WHERE id=?
	`, time.Now(), n.NotificationID)
	return err
}
