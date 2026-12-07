Functional Requirements
- The task management system should allow users to create, update, and delete tasks.
- Each task should have a title, description, due date, priority, and status (e.g., pending, in progress, completed).
- Users should be able to assign tasks to other users and set reminders for tasks.
- The system should support searching and filtering tasks based on various criteria (e.g., priority, due date, assigned user).
- Users should be able to mark tasks as completed and view their task history.
- The system should handle concurrent access to tasks and ensure data consistency.
- The system should be extensible to accommodate future enhancements and new features.


Phase 1 
Clarifications: 
- Since user can assign tasks to other users, then assuming users can also update and delete tasks assigned to any user.
- Similarly assuming users can also update and delete tasks assigned to them.
- Regarding task status transtions, assuming the status can only be updated by the system (e.g., from pending to in progress, from in progress to completed).


Phase 2
Entities: 
- Task (title, description, due-date, priority, status, assignedUser, createdBy, TaskState)
- TaskManager(map[taskId]Task)
- User (name, email)
- UserManager(map[userId]User)
- TaskStatus (Enum: pending, in progress, completed)
- TaskState (Interface) (methods: name, updateToPending, updateToInProgress, updateToCompleted)
- TaskManagement(TaskManager, UserManager)


Phase 3
Relationships:
- TaskManager --has a - Task
- UserManager --has a - User
- TaskManagement --has a - TaskManager
- TaskManagement --has a - UserManager
- Task --has a - TaskState


Phase 4
Core Data Structures:
- Using maps for storing tasks and users.
- Using interfaces for task state and task management.


Phase 5
Public API:
- AddUser(name, email)
- AddTask(title, description, due-date, priority, status, assignedUser, createdBy)
- UpdateTask(taskId, title, description, due-date, priority, status, assignedUser, createdBy)
- DeleteTask(taskId)
- UpdateTaskStatus(taskId, status, updatedBy)
- FilterTasksByStatus(status)
- FilterTasksByAssignedUser(assignedUser)
- FilterTasksByCreatedBy(createdBy)
