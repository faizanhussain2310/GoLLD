package main

import (
	"errors"
	"fmt"
	"time"
)

func main() {
	sys := NewTaskManagementSystem(NewUserManager(), NewTaskManager())

	// ── Create users ──────────────────────────────────────────────────────────
	aliceID := sys.AddUser("Alice", "alice@example.com")
	bobID := sys.AddUser("Bob", "bob@example.com")
	fmt.Printf("Users created: Alice=%d  Bob=%d\n\n", aliceID, bobID)

	// ── Create tasks ──────────────────────────────────────────────────────────
	due := time.Now().Add(48 * time.Hour)

	t1 := sys.AddTask("Design API", "Draft REST endpoints", due, aliceID, aliceID, HighPriority)
	t2 := sys.AddTask("Write tests", "Unit + race tests", due, bobID, aliceID, MediumPriority)
	t3 := sys.AddTask("Deploy to staging", "Docker compose up", due, bobID, bobID, LowPriority)
	fmt.Printf("Tasks created: t1=%d  t2=%d  t3=%d\n\n", t1, t2, t3)

	// ── State transitions ─────────────────────────────────────────────────────
	fmt.Println("── State Transitions ──")
	mustTransition(sys, t1, StatusInProgress)
	mustTransition(sys, t1, StatusCompleted)
	mustTransition(sys, t2, StatusInProgress)

	// Invalid transition: completed → in-progress
	err := sys.UpdateTaskStatus(t1, StatusInProgress)
	fmt.Printf("t1 completed→in-progress (expect error): %v\n\n", err)

	// ── Filters ───────────────────────────────────────────────────────────────
	fmt.Println("── Filter by status: pending ──")
	for _, t := range sys.FilterTaskByStatus(StatusPending) {
		fmt.Printf("  [%d] %s  state=%s\n", t.TaskId, t.Title, t.State.currentState())
	}

	fmt.Println("\n── Filter by assignedUser: Bob ──")
	for _, t := range sys.FilterTaskByAssignedUser(bobID) {
		fmt.Printf("  [%d] %s  state=%s\n", t.TaskId, t.Title, t.State.currentState())
	}

	fmt.Println("\n── Filter by priority: high ──")
	for _, t := range sys.FilterTaskByPriority(HighPriority) {
		fmt.Printf("  [%d] %s  priority=%s\n", t.TaskId, t.Title, t.Priority)
	}

	// ── Update (mutable fields only) ──────────────────────────────────────────
	fmt.Println("\n── Update t2 title ──")
	if err := sys.UpdateTask(t2, "Write tests (revised)", "Unit + race + integration", due, bobID, HighPriority); err != nil {
		fmt.Println("UpdateTask error:", err)
	}
	for _, t := range sys.FilterTaskByCreatedBy(aliceID) {
		fmt.Printf("  [%d] %s  priority=%s\n", t.TaskId, t.Title, t.Priority)
	}

	// ── Delete ────────────────────────────────────────────────────────────────
	fmt.Printf("\n── Delete t3 ──\n")
	fmt.Println("Delete t3:", sys.DeleteTask(t3))
	fmt.Println("Delete t3 again (expect error):", sys.DeleteTask(t3))

	// ── Delete non-existent ───────────────────────────────────────────────────
	err = sys.DeleteTask(9999)
	fmt.Printf("Delete unknown id: errors.Is(ErrTaskNotFound)=%v\n", errors.Is(err, ErrTaskNotFound))
}

func mustTransition(sys *TaskManagementSystemImpl, taskID int64, status TaskStatus) {
	if err := sys.UpdateTaskStatus(taskID, status); err != nil {
		fmt.Printf("  UNEXPECTED error transitioning task %d → %s: %v\n", taskID, status, err)
		return
	}
	fmt.Printf("  task %d → %s  ✓\n", taskID, status)
}
