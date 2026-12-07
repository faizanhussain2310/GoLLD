package main

import "sync/atomic"

type OrderType string

const (
	Buy  OrderType = "buy"
	Sell OrderType = "sell"
)

type Status string

const (
	Pending   Status = "pending"
	Executed  Status = "executed"
	Cancelled Status = "cancelled"
)

type OrderExecutionType interface {
	Execute()
}

type MarketOrder struct {
	orderId   int64
	symbol    string
	userId    int64
	quantity  int64
	orderType OrderType
	price     int64
	status    Status
}

var incrementalOrderId int64

func NewMarketOrder(symbol string, userId int64, quantity int64, orderType OrderType, price int64) *MarketOrder {
	return &MarketOrder{
		orderId:   atomic.AddInt64(&incrementalOrderId, 1),
		symbol:    symbol,
		userId:    userId,
		quantity:  quantity,
		orderType: orderType,
		price:     price,
		status:    Pending,
	}
}

func (m *MarketOrder) Execute() {
	m.status = Executed
}

// OrderManager is lock-free: callers must hold the coordinator lock (s.mu).
type OrderManager struct {
	orders  map[int64]OrderExecutionType
	history map[int64][]OrderExecutionType
}

func NewOrderManager() *OrderManager {
	return &OrderManager{
		orders:  make(map[int64]OrderExecutionType),
		history: make(map[int64][]OrderExecutionType),
	}
}

func (o *OrderManager) ExecuteOrder(symbol string, userId int64, quantity int64, orderType OrderType, price int64) int64 {
	order := NewMarketOrder(symbol, userId, quantity, orderType, price)
	order.Execute()
	o.orders[order.orderId] = order
	o.history[userId] = append(o.history[userId], order)
	return order.orderId
}

func (o *OrderManager) GetOrder(orderId int64) (OrderExecutionType, bool) {
	order, ok := o.orders[orderId]
	return order, ok
}

// GetOrderHistory returns a copy of the slice — the internal slice
// must never be shared (append would race with readers).
func (o *OrderManager) GetOrderHistory(userId int64) []OrderExecutionType {
	history := o.history[userId]
	out := make([]OrderExecutionType, len(history))
	copy(out, history)
	return out
}
