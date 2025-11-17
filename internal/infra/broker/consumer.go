package broker

import (
	"encoding/json"
	"log"
	"menu-parser/internal/domain"
	"menu-parser/internal/service"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	service *service.WorkerService
}

func NewConsumer(service *service.WorkerService) *Consumer {
	return &Consumer{service}
}

func (c *Consumer) Listen(ch *amqp.Channel) {

	go c.listenToParsingTasks(ch)
	go c.listenToProductUpdates(ch)

	forever := make(chan struct{})
	<-forever
}

func (c *Consumer) listenToParsingTasks(ch *amqp.Channel) {
	msgs, err := ch.Consume("menu-parsing.queue", "", false, false, false, false, nil)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Listening to parsing tasks...")
	go func() {
		for m := range msgs {
			c.processParsingTaskWithRetry(m)
		}
	}()
}

func (c *Consumer) processParsingTaskWithRetry(m amqp.Delivery) {
	log.Printf("Received parsing task: %s", m.Body)

	var parsingTask domain.ParsingTask
	err := json.Unmarshal(m.Body, &parsingTask)
	if err != nil {
		log.Printf("Failed to unmarshal parsing task: %v", err)
		m.Nack(false, false) // Reject without requeue (malformed message)
		return
	}

	// Process the task (service handles retries internally)
	err = c.service.ProcessParsingTaskMessage(parsingTask)
	if err != nil {
		log.Printf("Failed to process parsing task after all retries: %v", err)
		m.Nack(false, false) // Send to dead letter queue
		return
	}

	log.Printf("Successfully processed parsing task %s", parsingTask.ID.Hex())
	m.Ack(false)
}

func (c *Consumer) listenToProductUpdates(ch *amqp.Channel) {
	msgs, err := ch.Consume("product-status.queue", "", false, false, false, false, nil)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Listening to product status updates...")
	go func() {
		for m := range msgs {
			log.Printf("Received product status update: %s", m.Body)

			var statusAudit domain.ProductStatusAudit
			err := json.Unmarshal(m.Body, &statusAudit)
			if err != nil {
				log.Printf("Failed to unmarshal statusAudit: %v", err)
				m.Nack(false, false)
				continue
			}
			err = c.service.ProcessStatusAuditMessage(statusAudit)
			if err != nil {
				log.Printf("Failed to process statusAudit: %v", err)
				m.Nack(false, false)
				continue
			}

			m.Ack(false)
		}
	}()
}
