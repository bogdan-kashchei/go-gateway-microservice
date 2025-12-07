package rabbit

import (
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Rabbit struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

func NewRabbit(url string) (*Rabbit, error) {
	var err error
	var conn *amqp.Connection

	for {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}

		log.Println("RabbitMQ connection error:", err)
		time.Sleep(2 * time.Second)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	return &Rabbit{
		Conn:    conn,
		Channel: ch,
	}, nil
}

func (r *Rabbit) Close() {
	if r.Channel != nil {
		_ = r.Channel.Close()
	}
	if r.Conn != nil {
		_ = r.Conn.Close()
	}
}
