package rabbit

import (
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
)

func (r *Rabbit) Publish(queue string, msg interface{}) error {
	body, err := json.Marshal(msg)
    if err != nil {
        return err
    }

    return r.Channel.Publish(
        "",
        "messages",
        false,
        false,
        amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
			Headers: amqp.Table{
				"action": "webhook-callback",
			},
		},
    )

}
