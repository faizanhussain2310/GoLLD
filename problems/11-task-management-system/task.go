package main

import (
	"sync/atomic"
	"time"
)

type Priority string

const (
	LowPriority    Priority = "low"
	MediumPriority Priority = "medium"
	HighPriority   Priority = "high"
)

type Task struct {
	TaskId       int64
	Title        string
	Description  string
	DueDate      time.Time
	Priority     Priority
	AssignedUser int64
	CreatedBy    int64 // immutable after creation
	State        TaskState
}

var taskIdCounter int64

func NewTask(title, description string, dueDate time.Time, assignedUser, createdBy int64, priority Priority) *Task {
	taskId := atomic.AddInt64(&taskIdCounter, 1)
	return &Task{
		TaskId:       taskId,
		Title:        title,
		Description:  description,
		DueDate:      dueDate,
		AssignedUser: assignedUser,
		CreatedBy:    createdBy,
		State:        &PendingState{},
		Priority:     priority,
	}
}

// snapshot returns a shallow copy so callers cannot mutate internal state.
func (t *Task) snapshot() Task {
	return Task{
		TaskId:       t.TaskId,
		Title:        t.Title,
		Description:  t.Description,
		DueDate:      t.DueDate,
		Priority:     t.Priority,
		AssignedUser: t.AssignedUser,
		CreatedBy:    t.CreatedBy,
		State:        t.State,
	}
}
