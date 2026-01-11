package rabbitmq

import (
	"encoding/json"
	"fleet-management-system/internal/model"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	Conn  *amqp.Connection
	Ch    *amqp.Channel
	Queue amqp.Queue
}

func NewPublisher(url string) (*Publisher, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	err = ch.ExchangeDeclare(
		"fleet.events",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	q, err := ch.QueueDeclare(
		"geofence_alerts",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	err = ch.QueueBind(
		q.Name,
		"geofence_entry",
		"fleet.events",
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	return &Publisher{Conn: conn, Ch: ch, Queue: q}, nil
}

func (p *Publisher) Close() {
	if p.Ch != nil {
		p.Ch.Close()
	}
	if p.Conn != nil {
		p.Conn.Close()
	}
}

func (p *Publisher) PublishGeofenceEvent(event model.GeofenceEvent) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	err = p.Ch.Publish(
		"fleet.events",
		"geofence_entry",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	if err != nil {
		return err
	}
	log.Printf("Sent %s", body)
	return nil
}
