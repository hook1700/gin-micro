// Package model 领域实体。
package model

// Pay 支付实体。
type Pay struct {
	ID      string
	OrderID string
	Amount  int
}
