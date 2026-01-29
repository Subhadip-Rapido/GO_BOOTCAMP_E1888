package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserId    string             `bson:"userId" json:"userId"`
	Role      string             `bson:"role" json:"role"`
	Password  string             `bson:"password" json:"password"`
	IsActive  bool               `bson:"isActive" json:"isActive"`
	Address   []Address          `bson:"address" json:"address,omitempty"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt,omitempty"`
	UpdatedAt time.Time          `bson:"updatedAt" json:"updatedAt,omitempty"`
}

type Address struct {
	AddressId string `bson:"addressId" json:"addressId"`
	Address   string `bson:"address" json:"address"`
	City      string `bson:"city" json:"city"`
	State     string `bson:"state" json:"state"`
	Zip       string `bson:"zip" json:"zip"`
}

type Product struct {
	ProductID   primitive.ObjectID `bson:"_id,omitempty" json:"productId,omitempty"`
	ProductName string             `bsaon:"productName" json:"productName"`
	SKU         string             `bson:"sku" json:"sku"`
	Price       float64            `bson:"price" json:"price" binding:"required"`
	Stock       int                `bson:"stock" json:"stock" binding:"required"`
	Category    string             `bson:"category" json:"category" binding:"required"`
	CreatedBy   string             `bson:"createdBy" json:"createdBy" `
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt,omitempty"`
	UpdatedAt   time.Time          `bson:"updatedAt" json:"updatedAt,omitempty"`
}
