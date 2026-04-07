package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TransactionType string

const (
	TypeIncome  TransactionType = "income"
	TypeExpense TransactionType = "expense"
)

type Transaction struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Amount      float64            `bson:"amount"        json:"amount"`
	Type        TransactionType    `bson:"type"          json:"type"`
	Category    string             `bson:"category"      json:"category"`
	Date        time.Time          `bson:"date"          json:"date"`
	Notes       string             `bson:"notes"         json:"notes"`
	CreatedBy   primitive.ObjectID `bson:"created_by"    json:"created_by"`
	CreatedAt   time.Time          `bson:"created_at"    json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"    json:"updated_at"`
}

type CreateTransactionRequest struct {
	Amount   float64         `json:"amount"   validate:"required,gt=0"`
	Type     TransactionType `json:"type"     validate:"required,oneof=income expense"`
	Category string          `json:"category" validate:"required,min=1,max=100"`
	Date     string          `json:"date"     validate:"required"` // expects "YYYY-MM-DD"
	Notes    string          `json:"notes"    validate:"max=500"`
}

type UpdateTransactionRequest struct {
	Amount   float64         `json:"amount"   validate:"omitempty,gt=0"`
	Type     TransactionType `json:"type"     validate:"omitempty,oneof=income expense"`
	Category string          `json:"category" validate:"omitempty,min=1,max=100"`
	Date     string          `json:"date"`
	Notes    string          `json:"notes"    validate:"max=500"`
}

type TransactionFilter struct {
	Type      string `query:"type"`
	Category  string `query:"category"`
	StartDate string `query:"start_date"`
	EndDate   string `query:"end_date"`
	Page      int    `query:"page"`
	Limit     int    `query:"limit"`
}
