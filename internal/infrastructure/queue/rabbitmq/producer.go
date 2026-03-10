package rabbitmq

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"catena/notification-system/internal/domain"

	amqp "github.com/rabbitmq/amqp091-go"
)

func PublishPendingNotifications(ctx context.Context, db *sql.DB, rmq *amqp.Connection, ch *amqp.Channel) error {
	// Enable publisher confirms
	if err := ch.Confirm(false); err != nil {
		return fmt.Errorf("failed to put channel in confirm mode: %w", err)
	}

	confirms := ch.NotifyPublish(make(chan amqp.Confirmation, 1))

	rows, err := db.QueryContext(ctx, `
		SELECT id, type, recipient, subject, message
		FROM notifications
		WHERE status = 'pending'
		LIMIT 10
	`)
	if err != nil {
		return fmt.Errorf("failed to query pending notifications: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var n domain.NotificationMessage
		if err := rows.Scan(&n.NotificationID, &n.Type, &n.Recipient, &n.Subject, &n.Message); err != nil {
			log.Printf("Failed to scan notification: %v", err)
			continue
		}

		body, err := json.Marshal(n)
		if err != nil {
			log.Printf("Failed to marshal notification %s: %v", n.NotificationID, err)
			continue
		}

		// Publish message
		err = ch.PublishWithContext(
			ctx,
			"notifications_exchange", // exchange
			"notifications_queue",    // routing key
			false,                    // mandatory
			false,                    // immediate
			amqp.Publishing{
				ContentType:  "application/json",
				DeliveryMode: amqp.Persistent,
				Body:         body,
				Headers: amqp.Table{
					"x-retry-count": int32(0),
				},
			},
		)
		if err != nil {
			log.Printf("Failed to publish notification %s: %v", n.NotificationID, err)
			continue
		}

		// Wait for confirmation
		confirmed := <-confirms
		if !confirmed.Ack {
			log.Printf("Failed to receive ack for notification %s", n.NotificationID)
			continue
		}

		// Mark as processing
		_, err = db.ExecContext(ctx, "UPDATE notifications SET status = 'processing' WHERE id = ?", n.NotificationID)
		if err != nil {
			log.Printf("Failed to update status to processing for %s: %v", n.NotificationID, err)
		}
	}

	return rows.Err()
}
