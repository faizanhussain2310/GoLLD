package main

// TaskStatus typed constants — no more magic strings anywhere.
type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusInProgress TaskStatus = "in-progress"
	StatusCompleted  TaskStatus = "completed"
)

// State Pattern
// All transition methods return (TaskState, error) — the interface return type,
// not a concrete type. This is what makes Go interface satisfaction work.
type TaskState interface {
	currentState() TaskStatus
	transitionToPending() (TaskState, error)
	transitionToInProgress() (TaskState, error)
	transitionToCompleted() (TaskState, error)
}

// ─── PendingState ─────────────────────────────────────────────────────────────

type PendingState struct{}

func (p *PendingState) currentState() TaskStatus { return StatusPending }

func (p *PendingState) transitionToPending() (TaskState, error) {
	return nil, ErrInvalidMoveOfTaskState
}

func (p *PendingState) transitionToInProgress() (TaskState, error) {
	return &InProgressState{}, nil
}

func (p *PendingState) transitionToCompleted() (TaskState, error) {
	return nil, ErrInvalidMoveOfTaskState
}

// ─── InProgressState ──────────────────────────────────────────────────────────

type InProgressState struct{}

func (i *InProgressState) currentState() TaskStatus { return StatusInProgress }

func (i *InProgressState) transitionToPending() (TaskState, error) {
	return nil, ErrInvalidMoveOfTaskState
}

func (i *InProgressState) transitionToInProgress() (TaskState, error) {
	return nil, ErrInvalidMoveOfTaskState
}

func (i *InProgressState) transitionToCompleted() (TaskState, error) {
	return &CompletedState{}, nil
}

// ─── CompletedState ───────────────────────────────────────────────────────────

type CompletedState struct{}

func (c *CompletedState) currentState() TaskStatus { return StatusCompleted }

func (c *CompletedState) transitionToPending() (TaskState, error) {
	return nil, ErrInvalidMoveOfTaskState
}

func (c *CompletedState) transitionToInProgress() (TaskState, error) {
	return nil, ErrInvalidMoveOfTaskState
}

func (c *CompletedState) transitionToCompleted() (TaskState, error) {
	return nil, ErrInvalidMoveOfTaskState
}
