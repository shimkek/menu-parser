package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Menu struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name            string             `bson:"name" json:"name"`
	RestaurantID    string             `bson:"restaurant_id,omitempty" json:"restaurant_id,omitempty"`
	Products        []Product          `bson:"products" json:"products"`
	AttributeGroups []AttributeGroup   `bson:"attribute_groups" json:"attribute_groups"`
	Attributes      []Attribute        `bson:"attributes" json:"attributes"`
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at" json:"updated_at"`
}

type Product struct {
	ExternalID      string           `bson:"ext_id" json:"ext_id"`
	Name            string           `bson:"name" json:"name"`
	IsCombo         bool             `bson:"is_combo" json:"is_combo"`
	Status          string           `bson:"status" json:"status"`
	Price           int              `bson:"price" json:"price"`
	Description     string           `bson:"description" json:"description"`
	AttributeGroups []AttributeGroup `bson:"attribute_groups" json:"attribute_groups"`
}
type AttributeGroup struct {
	ExternalID string      `bson:"ext_id" json:"ext_id"`
	Name       string      `bson:"name" json:"name"`
	Min        int         `bson:"min" json:"min"`
	Max        int         `bson:"max" json:"max"`
	Attributes []Attribute `bson:"attributes" json:"attributes"`
}
type Attribute struct {
	ExternalID string `bson:"ext_id" json:"ext_id"`
	Name       string `bson:"name" json:"name"`
	Price      int    `bson:"price" json:"price"`
	Min        int    `bson:"min" json:"min"`
	Max        int    `bson:"max" json:"max"`
}
