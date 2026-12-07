package main

import (
	"sync"
	"sync/atomic"
)

type currency string

const (
	INR currency = "INR"
	USD currency = "USD"
	EUR currency = "EUR"
)

type Group struct {
	Id        int32
	name      string
	currency  currency
	members   map[int32]struct{}
	balances  map[int32]map[int32]float32
}

var incrementalGroupId int32

func CreateNewGroup(createdBy int32, name string, currency currency) *Group {
	group := &Group{
		Id:        atomic.AddInt32(&incrementalGroupId, 1),
		name:      name,
		currency:  currency,
		members:   make(map[int32]struct{}),
		balances:  make(map[int32]map[int32]float32),
	}
	group.members[createdBy] = struct{}{}
	return group
}

func (g *Group) AddMember(member int32) {
	g.members[member] = struct{}{}
}

func (g *Group) AddSplit(paidBy int32, split map[int32]float32) {
	for user, amount := range split {
		if g.balances[paidBy] == nil {
			g.balances[paidBy] = make(map[int32]float32)
		}
		if g.balances[user] == nil {
			g.balances[user] = make(map[int32]float32)
		}
		g.balances[paidBy][user] -= amount
		g.balances[user][paidBy] += amount
	}
}

func (g *Group) GetGroupSplit() map[int32]map[int32]float32 {
	copyMap := make(map[int32]map[int32]float32)
	for user, amount := range g.balances {
		copyMap[user] = make(map[int32]float32)
		for member, balance := range amount {
			copyMap[user][member] = balance
		}
	}
	return copyMap
}

func (g *Group) GetGroupMembers() map[int32]float32 {
	copyMap := make(map[int32]float32)
	for member := range g.members {
		copyMap[member] = 0
	}
	return copyMap
}


type GroupManager struct {
	mu    sync.RWMutex
	groups map[int32]*Group
}

func NewGroupManager() *GroupManager {
	return &GroupManager{
		groups: make(map[int32]*Group),
	}
}

func (gm *GroupManager) AddGroup(createdBy int32, name string, currency currency) int32 {
	gm.mu.Lock()
	defer gm.mu.Unlock()
	group := CreateNewGroup(createdBy, name, currency)
	gm.groups[group.Id] = group
	return group.Id
}

func (gm *GroupManager) AddMember(groupId int32, member int32) error {
	gm.mu.Lock()
	defer gm.mu.Unlock()
	group, ok := gm.groups[groupId]; if !ok {
		return ErrGroupNotFound
	}
	if _, ok := group.members[member]; ok {
		return ErrUserAlreadyInGroup
	}
	group.AddMember(member)
	return nil
}

func (gm *GroupManager) ApplySplit(groupId int32, paidBy int32, split map[int32]float32) error {
	gm.mu.Lock()
	defer gm.mu.Unlock()

	group, ok := gm.groups[groupId]
	if !ok {
		return ErrGroupNotFound
	}
	if _, ok := group.members[paidBy]; !ok {
		return ErrUserNotFoundInGroup
	}
	for user := range split {
		if _, ok := group.members[user]; !ok {
			return ErrUserNotFoundInGroup
		}
	}
	group.AddSplit(paidBy, split)
	return nil
}

func (gm *GroupManager) GetGroupSplit(groupId int32) (map[int32]map[int32]float32, error) {
	gm.mu.RLock()
	defer gm.mu.RUnlock()
	group, ok := gm.groups[groupId]; if !ok {
		return nil, ErrGroupNotFound
	}
	return group.GetGroupSplit(), nil
}

func (gm *GroupManager) GetGroupMembers(groupId int32) (map[int32]float32, error) {
	gm.mu.RLock()
	defer gm.mu.RUnlock()
	group, ok := gm.groups[groupId]; if !ok {
		return nil, ErrGroupNotFound
	}
	
	return group.GetGroupMembers(), nil
}

func (gm *GroupManager) IsGroupPresent(groupId int32) bool {
	gm.mu.RLock()
	defer gm.mu.RUnlock()
	_, ok := gm.groups[groupId]
	return ok
}

func (gm *GroupManager) IsUserPresentInGroup(groupId, userId int32) bool {
	gm.mu.RLock()
	defer gm.mu.RUnlock()
	group, ok := gm.groups[groupId]
	if !ok {
		return false
	}
	_, ok = group.members[userId]
	return ok
}

func (gm *GroupManager) ClearSplit(groupId, paidBy, paidTo int32) error {
	gm.mu.Lock()
	defer gm.mu.Unlock()
	group, ok := gm.groups[groupId]
	if !ok {
		return ErrGroupNotFound
	}
	if _, ok := group.members[paidBy]; !ok {
		return ErrUserNotFoundInGroup
	}
	if _, ok := group.members[paidTo]; !ok {
		return ErrUserNotFoundInGroup
	}
	group.balances[paidBy][paidTo] = 0
	group.balances[paidTo][paidBy] = 0
	return nil
}