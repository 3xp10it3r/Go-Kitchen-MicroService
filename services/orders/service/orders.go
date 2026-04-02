package service

import (
	"context"
	"fmt"

	"github.com/3xp10it3r/Go-Kitchen-Micro-Service/services/common/genproto/orders"
)

var ordersDb = make([]*orders.Order, 0)

type OrderService struct {
	// Store
}

func NewOrderService() *OrderService {
	return &OrderService{}
}

func (s *OrderService) CreateOrder(ctx context.Context, order *orders.Order) error {
	ordersDb = append(ordersDb, order)

	fmt.Println(ordersDb)

	return nil
}
