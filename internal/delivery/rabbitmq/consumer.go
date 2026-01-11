package rabbitmq

import (
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	Conn *amqp.Connection
	Ch   *amqp.Channel
}

func NewConsumer(url string) (*Consumer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	// Set QoS to 1 to ensure we process one by one and allow backlog to build up
	// so it can be viewed in RabbitMQ UI
	if err := ch.Qos(1, 0, false); err != nil {
		return nil, err
	}

	// Ensure queue exists (idempotent)
	_, err = ch.QueueDeclare(
		"geofence_alerts", // queue name nya
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	return &Consumer{Conn: conn, Ch: ch}, nil
}

func (c *Consumer) StartConsuming() {
	msgs, err := c.Ch.Consume(
		"geofence_alerts",
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Printf("Failed to register a consumer: %v", err)
		return
	}

	go func() {
		for d := range msgs {
			log.Printf("Geofence Alert Received: %s", d.Body)
			// uncomment/comment time sleep ini untuk bisa melihat di rabbitMQ GUI nya
			time.Sleep(3 * time.Second)
			d.Ack(false)
		}
	}()
}

func (c *Consumer) Close() {
	if c.Ch != nil {
		c.Ch.Close()
	}
	if c.Conn != nil {
		c.Conn.Close()
	}
}
