package rabbit

import (
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
)

func (r *Rabbit) Publish(queue string, data interface{}) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}

	_, err = r.Channel.QueueDeclare(
		queue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	return r.Channel.Publish(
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
