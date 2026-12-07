package main

import (
	"sync"
	"time"
)

type TaskManagementSystem interface {
	AddUser(name, email string) int64
	AddTask(title, description string, dueDate time.Time, assignedUser, createdBy int64, priority Priority) int64
	UpdateTask(taskID int64, title, description string, dueDate time.Time, assignedUser int64, priority Priority) error
	DeleteTask(taskID int64) error
	UpdateTaskStatus(taskID int64, status TaskStatus) error
	FilterTaskByStatus(status TaskStatus) []Task
	FilterTaskByAssignedUser(assignedUser int64) []Task
	FilterTaskByCreatedBy(createdBy int64) []Task
	FilterTaskByPriority(priority Priority) []Task
}

var _ TaskManagementSystem = (*TaskManagementSystemImpl)(nil)

type TaskManagementSystemImpl struct {
	userManager *UserManager
	taskManager *TaskManager
	mu          sync.Mutex
}

func NewTaskManagementSystem(userManager *UserManager, taskManager *TaskManager) *TaskManagementSystemImpl {
	return &TaskManagementSystemImpl{
		userManager: userManager,
		taskManager: taskManager,
	}
}

// AddUser creates and stores a new user. Returns the assigned user ID.
func (t *TaskManagementSystemImpl) AddUser(name, email string) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	user := NewUser(name, email)
	t.userManager.AddUser(user)
	return user.UserId
}

// AddTask creates and stores a new task. Returns the assigned task ID.
func (t *TaskManagementSystemImpl) AddTask(title, description string, dueDate time.Time, assignedUser, createdBy int64, priority Priority) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	task := NewTask(title, description, dueDate, assignedUser, createdBy, priority)
	t.taskManager.AddTask(task)
	return task.TaskId
}

// UpdateTask mutates mutable fields only. CreatedBy is intentionally excluded —
// it is immutable once the task is created.
func (t *TaskManagementSystemImpl) UpdateTask(taskID int64, title, description string, dueDate time.Time, assignedUser int64, priority Priority) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	task, err := t.taskManager.GetTask(taskID)
	if err != nil {
		return err
	}
	task.Title = title
	task.Description = description
	task.DueDate = dueDate
	task.AssignedUser = assignedUser
	task.Priority = priority
	return nil
}

func (t *TaskManagementSystemImpl) DeleteTask(taskID int64) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.taskManager.DeleteTask(taskID)
}

// UpdateTaskStatus drives the state machine. Uses typed TaskStatus — no magic strings.
func (t *TaskManagementSystemImpl) UpdateTaskStatus(taskID int64, status TaskStatus) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	task, err := t.taskManager.GetTask(taskID)
	if err != nil {
		return err
	}
	var newState TaskState
	switch status {
	case StatusPending:
		newState, err = task.State.transitionToPending()
	case StatusInProgress:
		newState, err = task.State.transitionToInProgress()
	case StatusCompleted:
		newState, err = task.State.transitionToCompleted()
	default:
		return ErrInvalidTaskStatus
	}
	if err != nil {
		return err
	}
	task.State = newState
	return nil
}

// FilterTaskByStatus returns snapshots (value copies) — callers cannot mutate
// internal task state without going through the system's lock.
func (t *TaskManagementSystemImpl) FilterTaskByStatus(status TaskStatus) []Task {
	t.mu.Lock()
	defer t.mu.Unlock()
	var result []Task
	for _, task := range t.taskManager.tasks {
		if task.State.currentState() == status {
			result = append(result, task.snapshot())
		}
	}
	return result
}

func (t *TaskManagementSystemImpl) FilterTaskByCreatedBy(createdBy int64) []Task {
	t.mu.Lock()
	defer t.mu.Unlock()
	var result []Task
	for _, task := range t.taskManager.tasks {
		if task.CreatedBy == createdBy {
			result = append(result, task.snapshot())
		}
	}
	return result
}

func (t *TaskManagementSystemImpl) FilterTaskByAssignedUser(assignee int64) []Task {
	t.mu.Lock()
	defer t.mu.Unlock()
	var result []Task
	for _, task := range t.taskManager.tasks {
		if task.AssignedUser == assignee {
			result = append(result, task.snapshot())
		}
	}
	return result
}

func (t *TaskManagementSystemImpl) FilterTaskByPriority(priority Priority) []Task {
	t.mu.Lock()
	defer t.mu.Unlock()
	var result []Task
	for _, task := range t.taskManager.tasks {
		if task.Priority == priority {
			result = append(result, task.snapshot())
		}
	}
	return result
}
