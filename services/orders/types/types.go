package types

import (
	"context"

	"github.com/3xp10it3r/Go-Kitchen-Micro-Service/services/common/genproto/orders"
)

type OrderService interface {
	CreateOrder(context.Context, *orders.Order) error
}
