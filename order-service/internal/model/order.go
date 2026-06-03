// Package model 定义领域实体。
package model

// Order 订单实体。
type Order struct {
	ID     string
	UserID string
	Amount int
}
