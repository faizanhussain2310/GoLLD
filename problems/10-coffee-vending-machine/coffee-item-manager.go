package main

type CoffeeItemManager struct {
	items map[CoffeeType]*CoffeeItem
}

func NewCoffeeItemManager() *CoffeeItemManager {
	return &CoffeeItemManager{
		items: make(map[CoffeeType]*CoffeeItem),
	}
}

func (m *CoffeeItemManager) AddItem(item *CoffeeItem) {
	m.items[item.name] = item
}

func (m *CoffeeItemManager) CheckItem(name CoffeeType) bool {
	_, ok := m.items[name]
	return ok
}

func (m *CoffeeItemManager) GetItem(name CoffeeType) (*CoffeeItem, error) {
	item, ok := m.items[name]
	if !ok {
		return nil, ErrCoffeeTypeNotFound
	}
	return item, nil
}

func (m *CoffeeItemManager) GetAllItems() []*CoffeeItem {
	items := make([]*CoffeeItem, 0, len(m.items))
	for _, item := range m.items {
		items = append(items, item)
	}
	return items
}

