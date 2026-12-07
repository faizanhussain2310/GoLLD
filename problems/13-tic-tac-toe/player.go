package main

import (
	"sync/atomic"
	"sync"
)

type Player struct {
	id int64
	name string
}

var playerIdCounter int64

func NewPlayer(name string) *Player {
	id := atomic.AddInt64(&playerIdCounter, 1)
	return &Player{
		id: id,
		name: name,
	}
}

type PlayerManager struct {
	players map[int64]*Player
	mu sync.RWMutex
}

func NewPlayerManager() *PlayerManager {
	return &PlayerManager{
		players: make(map[int64]*Player),
	}
}

func (pm *PlayerManager) AddPlayer(name string) int64 {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	player := NewPlayer(name)
	pm.players[player.id] = player
	return player.id
}

func (pm *PlayerManager) GetPlayer(id int64) (*Player, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	
	player, ok := pm.players[id]; if !ok {
		return nil, ErrPlayerNotFound
	}
	return player, nil
}
