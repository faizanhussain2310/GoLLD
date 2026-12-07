package main

import (
	"sync"
)

type Tag struct {
	name string
}

func NewTag(name string) *Tag {
	return &Tag{
		name: name,
	}
}

type TagManager struct {
	tags map[string]*Tag
	mu sync.Mutex
}

func NewTagManager() *TagManager {
	return &TagManager{
		tags: make(map[string]*Tag),
	}
}

func (tm *TagManager) AddTag(name string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if _, ok := tm.tags[name]; ok{
		return ErrTagAlreadyExists
	}
	tm.tags[name] = NewTag(name)
	return nil
}

func (tm *TagManager) GetTag(name string) (*Tag, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if tag, ok := tm.tags[name]; ok {
		return tag, nil
	}
	return nil, ErrTagNotFound
}
