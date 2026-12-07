package main

import "sync"

type StockBrokerage interface {
	RegisterUser(name, email string) int64
	Deposit(accountId, amount int64) error
	Withdraw(accountId, amount int64) error
	AddStock(symbol string, name string, price int64) error
	UpdateStockPrice(symbol string, newPrice int64) error
	GetStockQuote(symbol string) (Stock, error)
	PlaceOrder(accountId int64, symbol string, qty int64, orderType OrderType) (int64, error)
	GetPortfolio(accountId int64) (map[string]int64, error)
	GetOrderHistory(accountId int64) ([]OrderExecutionType, error)
}

type StockBrokerageImpl struct {
	mu               sync.RWMutex
	userManager      *UserManager
	stockManager     *StockManager
	orderManager     *OrderManager
	portfolioManager *PortfolioManager
}

var _ StockBrokerage = (*StockBrokerageImpl)(nil)

func NewStockBrokerage() *StockBrokerageImpl {
	return &StockBrokerageImpl{
		userManager:      NewUserManager(),
		stockManager:     NewStockManager(),
		orderManager:     NewOrderManager(),
		portfolioManager: NewPortfolioManager(),
	}
}

func (s *StockBrokerageImpl) RegisterUser(name, email string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.userManager.AddUser(name, email)
}

func (s *StockBrokerageImpl) Deposit(accountId, amount int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.userManager.AddFunds(accountId, amount)
}

func (s *StockBrokerageImpl) Withdraw(accountId, amount int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.userManager.Withdraw(accountId, amount)
}

func (s *StockBrokerageImpl) AddStock(symbol string, name string, price int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stockManager.AddStock(symbol, name, price)
}

func (s *StockBrokerageImpl) UpdateStockPrice(symbol string, newPrice int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stockManager.ChangeStockPrice(symbol, newPrice)
}

func (s *StockBrokerageImpl) GetStockQuote(symbol string) (Stock, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stockManager.GetStock(symbol)
}

// PlaceOrder is a transaction across funds, holdings, and order history.
// The coordinator lock makes the whole sequence atomic; managers are
// lock-free internally.
func (s *StockBrokerageImpl) PlaceOrder(accountId int64, symbol string, qty int64, orderType OrderType) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.userManager.IsAccountValid(accountId) {
		return -1, ErrInvalidAccount
	}
	stock, err := s.stockManager.GetStock(symbol)
	if err != nil {
		return -1, err
	}
	totalCost := stock.price * qty

	switch orderType {
	case Buy:
		if err := s.userManager.LockFunds(accountId, totalCost); err != nil {
			return -1, err
		}
		orderId := s.orderManager.ExecuteOrder(symbol, accountId, qty, orderType, stock.price)
		s.portfolioManager.AddStock(accountId, symbol, qty)
		if err := s.userManager.ReduceFunds(accountId); err != nil {
			// rollback: undo holdings update and unlock funds
			s.portfolioManager.RemoveStock(accountId, symbol, qty)
			s.userManager.UnlockFunds(accountId)
			return -1, err
		}
		return orderId, nil
	case Sell:
		if s.portfolioManager.GetHoldings(accountId, symbol) < qty {
			return -1, ErrInsufficientHoldings
		}
		s.portfolioManager.RemoveStock(accountId, symbol, qty)
		orderId := s.orderManager.ExecuteOrder(symbol, accountId, qty, orderType, stock.price)
		s.userManager.AddFunds(accountId, totalCost)
		return orderId, nil
	default:
		return -1, ErrInvalidOrderType
	}
}

func (s *StockBrokerageImpl) GetPortfolio(accountId int64) (map[string]int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.userManager.IsAccountValid(accountId) {
		return nil, ErrInvalidAccount
	}
	return s.portfolioManager.GetPortfolio(accountId), nil
}

func (s *StockBrokerageImpl) GetOrderHistory(accountId int64) ([]OrderExecutionType, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.userManager.IsAccountValid(accountId) {
		return nil, ErrInvalidAccount
	}
	return s.orderManager.GetOrderHistory(accountId), nil
}
