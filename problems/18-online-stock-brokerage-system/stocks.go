package main

type Stock struct {
	symbol string
	name   string
	price  int64
}

func NewStock(symbol, name string, price int64) *Stock {
	return &Stock{
		symbol: symbol,
		name:   name,
		price:  price,
	}
}

// StockManager is lock-free: callers must hold the coordinator lock (s.mu).
type StockManager struct {
	stocks map[string]*Stock
}

func NewStockManager() *StockManager {
	return &StockManager{
		stocks: make(map[string]*Stock),
	}
}

func (sm *StockManager) AddStock(symbol, name string, price int64) error {
	if _, exists := sm.stocks[symbol]; exists {
		return ErrStockAlreadyExists
	}
	sm.stocks[symbol] = NewStock(symbol, name, price)
	return nil
}

func (sm *StockManager) ChangeStockPrice(symbol string, price int64) error {
	stock, err := sm.getStock(symbol)
	if err != nil {
		return err
	}
	stock.price = price
	return nil
}

func (sm *StockManager) getStock(symbol string) (*Stock, error) {
	stock, exists := sm.stocks[symbol]
	if !exists {
		return nil, ErrStockNotFound
	}
	return stock, nil
}

// GetStock returns a copy of the stock with the given symbol.
// Copy must happen under the coordinator lock.
func (sm *StockManager) GetStock(symbol string) (Stock, error) {
	stock, err := sm.getStock(symbol)
	if err != nil {
		return Stock{}, err
	}
	return Stock{symbol: stock.symbol, name: stock.name, price: stock.price}, nil
}

func (sm *StockManager) IsStockValid(symbol string) bool {
	_, ok := sm.stocks[symbol]
	return ok
}
