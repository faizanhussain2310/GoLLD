package main

type TaskManager struct {
	tasks map[int64]*Task
}

func NewTaskManager() *TaskManager {
	return &TaskManager{
		tasks: make(map[int64]*Task),
	}
}

func (tm *TaskManager) AddTask(task *Task) {
	tm.tasks[task.TaskId] = task
}

func (tm *TaskManager) GetTask(taskId int64) (*Task, error) {
	task, ok := tm.tasks[taskId]
	if !ok {
		return nil, ErrTaskNotFound
	}
	return task, nil
}

func (tm *TaskManager) DeleteTask(taskId int64) error {
	if _, ok := tm.tasks[taskId]; !ok {
		return ErrTaskNotFound
	}
	delete(tm.tasks, taskId)
	return nil
}

