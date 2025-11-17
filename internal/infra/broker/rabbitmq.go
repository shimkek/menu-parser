package broker

import (
	"log"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

const MaxRetryCount = 3
const DLQ = "dlq_main"

func Connect() (*amqp.Channel, func() error) {
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://admin:admin123@rabbitmq:5672/"
	}

	conn, err := amqp.Dial(rabbitmqURL)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("Failed to open a channel:", err)
	}

	// exchanges
	err = ch.ExchangeDeclare("product-status.exchange", "direct", true, false, false, false, nil)
	if err != nil {
		log.Fatal("Failed to declare an exchange:", err)
	}

	err = ch.ExchangeDeclare("menu-parsing.exchange", "direct", true, false, false, false, nil)
	if err != nil {
		log.Fatal("Failed to declare an exchange:", err)
	}

	// queues
	_, err = ch.QueueDeclare("menu-parsing.queue", true, false, false, false, nil)
	if err != nil {
		log.Fatal(err)
	}

	err = ch.QueueBind("menu-parsing.queue", "parse.menu", "menu-parsing.exchange", false, nil)
	if err != nil {
		log.Fatal(err)
	}

	_, err = ch.QueueDeclare("product-status.queue", true, false, false, false, nil)
	if err != nil {
		log.Fatal(err)
	}

	err = ch.QueueBind("product-status.queue", "product.status", "product-status.exchange", false, nil)
	if err != nil {
		log.Fatal(err)
	}

	// err = createDLQAndDLX(ch)
	// if err != nil {
	// 	log.Fatal("Failed to create DLQ:", err)
	// }
	// defer conn.Close()
	return ch, conn.Close
}
