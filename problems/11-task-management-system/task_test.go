package main

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// ── helpers ───────────────────────────────────────────────────────────────────

func newSystem() *TaskManagementSystemImpl {
	return NewTaskManagementSystem(NewUserManager(), NewTaskManager())
}

func addUser(sys *TaskManagementSystemImpl) int64 {
	return sys.AddUser("Alice", "alice@example.com")
}

func addTask(sys *TaskManagementSystemImpl, assignee, creator int64) int64 {
	return sys.AddTask("title", "desc", time.Now().Add(time.Hour), assignee, creator, HighPriority)
}

// ── state transitions ─────────────────────────────────────────────────────────

func TestStateTransitions_HappyPath(t *testing.T) {
	sys := newSystem()
	uid := addUser(sys)
	tid := addTask(sys, uid, uid)

	if err := sys.UpdateTaskStatus(tid, StatusInProgress); err != nil {
		t.Fatalf("pending→in-progress: %v", err)
	}
	if err := sys.UpdateTaskStatus(tid, StatusCompleted); err != nil {
		t.Fatalf("in-progress→completed: %v", err)
	}
}

func TestStateTransitions_InvalidMoves(t *testing.T) {
	sys := newSystem()
	uid := addUser(sys)

	// pending → completed (skip) must fail
	tid := addTask(sys, uid, uid)
	if err := sys.UpdateTaskStatus(tid, StatusCompleted); !errors.Is(err, ErrInvalidMoveOfTaskState) {
		t.Fatalf("pending→completed: expected ErrInvalidMoveOfTaskState, got %v", err)
	}

	// completed → in-progress must fail
	tid2 := addTask(sys, uid, uid)
	_ = sys.UpdateTaskStatus(tid2, StatusInProgress)
	_ = sys.UpdateTaskStatus(tid2, StatusCompleted)
	if err := sys.UpdateTaskStatus(tid2, StatusInProgress); !errors.Is(err, ErrInvalidMoveOfTaskState) {
		t.Fatalf("completed→in-progress: expected ErrInvalidMoveOfTaskState, got %v", err)
	}
}

func TestUpdateTaskStatus_InvalidStatus(t *testing.T) {
	sys := newSystem()
	uid := addUser(sys)
	tid := addTask(sys, uid, uid)
	if err := sys.UpdateTaskStatus(tid, "bogus"); !errors.Is(err, ErrInvalidTaskStatus) {
		t.Fatalf("expected ErrInvalidTaskStatus, got %v", err)
	}
}

func TestUpdateTaskStatus_UnknownTask(t *testing.T) {
	sys := newSystem()
	if err := sys.UpdateTaskStatus(9999, StatusInProgress); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound, got %v", err)
	}
}

// ── task CRUD ─────────────────────────────────────────────────────────────────

func TestAddTask_ReturnsID(t *testing.T) {
	sys := newSystem()
	uid := addUser(sys)
	t1 := addTask(sys, uid, uid)
	t2 := addTask(sys, uid, uid)
	if t1 == t2 {
		t.Fatal("expected unique task IDs")
	}
}

func TestDeleteTask_HappyPath(t *testing.T) {
	sys := newSystem()
	uid := addUser(sys)
	tid := addTask(sys, uid, uid)
	if err := sys.DeleteTask(tid); err != nil {
		t.Fatal(err)
	}
	// second delete should return ErrTaskNotFound
	if err := sys.DeleteTask(tid); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound, got %v", err)
	}
}

func TestUpdateTask_DoesNotMutateCreatedBy(t *testing.T) {
	sys := newSystem()
	alice := addUser(sys)
	bob := sys.AddUser("Bob", "bob@example.com")
	tid := addTask(sys, alice, alice)

	// UpdateTask signature has no createdBy — can't accidentally change it.
	// We verify the snapshot's CreatedBy stays as alice.
	if err := sys.UpdateTask(tid, "new title", "new desc", time.Now().Add(time.Hour), bob, LowPriority); err != nil {
		t.Fatal(err)
	}
	tasks := sys.FilterTaskByCreatedBy(alice)
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task created by alice, got %d", len(tasks))
	}
	if tasks[0].Title != "new title" {
		t.Fatalf("title not updated: %s", tasks[0].Title)
	}
}

// ── filters ───────────────────────────────────────────────────────────────────

func TestFilterByStatus(t *testing.T) {
	sys := newSystem()
	uid := addUser(sys)
	t1 := addTask(sys, uid, uid)
	t2 := addTask(sys, uid, uid)
	_ = sys.UpdateTaskStatus(t1, StatusInProgress)
	_ = t2 // stays pending

	pending := sys.FilterTaskByStatus(StatusPending)
	inProg := sys.FilterTaskByStatus(StatusInProgress)

	if len(pending) != 1 {
		t.Fatalf("expected 1 pending, got %d", len(pending))
	}
	if len(inProg) != 1 {
		t.Fatalf("expected 1 in-progress, got %d", len(inProg))
	}
}

func TestFilterByPriority(t *testing.T) {
	sys := newSystem()
	uid := addUser(sys)
	sys.AddTask("hi", "d", time.Now().Add(time.Hour), uid, uid, HighPriority)
	sys.AddTask("lo", "d", time.Now().Add(time.Hour), uid, uid, LowPriority)

	high := sys.FilterTaskByPriority(HighPriority)
	if len(high) != 1 {
		t.Fatalf("expected 1 high-priority task, got %d", len(high))
	}
}

func TestFilterByAssignedUser(t *testing.T) {
	sys := newSystem()
	alice := addUser(sys)
	bob := sys.AddUser("Bob", "bob@example.com")
	sys.AddTask("a", "d", time.Now().Add(time.Hour), alice, alice, LowPriority)
	sys.AddTask("b", "d", time.Now().Add(time.Hour), bob, alice, LowPriority)

	aliceTasks := sys.FilterTaskByAssignedUser(alice)
	if len(aliceTasks) != 1 {
		t.Fatalf("expected 1 task for alice, got %d", len(aliceTasks))
	}
}

// ── snapshots do not leak internal refs ───────────────────────────────────────

func TestFilter_ReturnsCopies_NotInternalRefs(t *testing.T) {
	sys := newSystem()
	uid := addUser(sys)
	addTask(sys, uid, uid)

	snapshots := sys.FilterTaskByStatus(StatusPending)
	if len(snapshots) != 1 {
		t.Fatal("expected 1 task")
	}
	// Mutate the snapshot — internal task must be unchanged.
	snapshots[0].Title = "mutated"

	// Re-filter and verify original is intact.
	again := sys.FilterTaskByStatus(StatusPending)
	if again[0].Title == "mutated" {
		t.Fatal("filter returned internal pointer — snapshot isolation broken")
	}
}

// ── concurrency / race detector ───────────────────────────────────────────────

func TestConcurrent_NoRace(t *testing.T) {
	sys := newSystem()
	uid := sys.AddUser("racer", "r@r.com")

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tid := sys.AddTask("t", "d", time.Now().Add(time.Hour), uid, uid, HighPriority)
			_ = sys.UpdateTaskStatus(tid, StatusInProgress)
			_ = sys.FilterTaskByStatus(StatusInProgress)
			_ = sys.FilterTaskByAssignedUser(uid)
		}()
	}
	wg.Wait()
	// Run with: go test -race ./...
}
