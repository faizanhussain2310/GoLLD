package main

// PortfolioManager is lock-free: callers must hold the coordinator lock (s.mu).
type PortfolioManager struct {
	userStocks map[int64]map[string]int64
}

func NewPortfolioManager() *PortfolioManager {
	return &PortfolioManager{
		userStocks: make(map[int64]map[string]int64),
	}
}

func (p *PortfolioManager) AddStock(accountID int64, symbol string, quantity int64) {
	if p.userStocks[accountID] == nil {
		p.userStocks[accountID] = make(map[string]int64)
	}
	p.userStocks[accountID][symbol] += quantity
}

func (p *PortfolioManager) RemoveStock(accountID int64, symbol string, quantity int64) {
	holdings := p.userStocks[accountID]
	if holdings == nil {
		return
	}
	holdings[symbol] -= quantity
}

func (p *PortfolioManager) GetHoldings(accountID int64, symbol string) int64 {
	return p.userStocks[accountID][symbol]
}

// GetPortfolio returns a copy — internal map must never be shared.
func (p *PortfolioManager) GetPortfolio(accountID int64) map[string]int64 {
	portfolio := make(map[string]int64, len(p.userStocks[accountID]))
	for symbol, quantity := range p.userStocks[accountID] {
		portfolio[symbol] = quantity
	}
	return portfolio
}
