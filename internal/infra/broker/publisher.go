package broker

import (
	"encoding/json"
	"menu-parser/internal/domain"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Publisher struct {
	Channel *amqp.Channel
}

func NewPublisher(channel *amqp.Channel) *Publisher {
	return &Publisher{channel}
}

func (p *Publisher) PublishParsingTask(taskID, spreadsheetID, restaurantName string) error {
	msg := map[string]string{
		"id":              taskID,
		"spreadsheet_id":  spreadsheetID,
		"restaurant_name": restaurantName,
	}
	msgJson, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	err = p.Channel.Publish(
		"menu-parsing.exchange",
		"parse.menu",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(msgJson),
		},
	)
	return err
}

func (p *Publisher) PublishProductStatus(eventType, productID, newStatus, reason, userID, menuID string, timestamp time.Time) error {
	objectMenuID, err := primitive.ObjectIDFromHex(menuID)
	if err != nil {
		return err
	}
	audit := domain.ProductStatusAudit{
		ID:        primitive.NewObjectID(),
		ProductID: productID,
		MenuID:    objectMenuID,
		EventType: eventType,
		NewStatus: newStatus,
		Reason:    reason,
		UserID:    userID,
		Timestamp: timestamp,
	}

	msgJson, err := json.Marshal(audit)
	if err != nil {
		return err
	}

	err = p.Channel.Publish(
		"product-status.exchange",
		"product.status",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(msgJson),
		},
	)
	return err
}
