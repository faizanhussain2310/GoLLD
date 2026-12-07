package main

import (
	"sync"
	"sync/atomic"
)

var driverIDCounter int64

type Driver struct {
	id      int64
	license string
}

func NewDriver(license string) *Driver {
	id := atomic.AddInt64(&driverIDCounter, 1)
	return &Driver{id: id, license: license}
}

type DriverManager struct {
	drivers map[int64]*Driver
	mu      sync.RWMutex
}

func NewDriverManager() *DriverManager {
	return &DriverManager{
		drivers: make(map[int64]*Driver),
	}
}

func (dm *DriverManager) AddDriver(license string) int64 {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	driver := NewDriver(license)
	dm.drivers[driver.id] = driver
	return driver.id
}

func (dm *DriverManager) GetDriver(id int64) (*Driver, bool) {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	driver, ok := dm.drivers[id]
	return driver, ok
}
