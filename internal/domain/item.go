package domain

import "time"

type ItemType string

const (
	ItemTypeIncome  ItemType = "income"
	ItemTypeExpense ItemType = "expense"
)

type Item struct {
	ID          int64
	Type        ItemType
	Amount      float64
	OccurredAt  time.Time
	Category    string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
