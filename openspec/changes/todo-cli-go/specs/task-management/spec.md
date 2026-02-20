# Spec: Task Management

## ADDED Requirements

### Requirement: Create Task
The system SHALL allow creating a new task with a title and an optional priority.

#### Scenario: Create task with default priority
- **WHEN** a task is created with only a title
- **THEN** a new task object is instantiated
- **AND** the ID is auto-incremented
- **AND** the status is set to 'Pending'
- **AND** the priority is set to 'Low' (default)
- **AND** the creation timestamp is set to now

#### Scenario: Create task with specified priority
- **WHEN** a task is created with a title and a priority (e.g., 'High')
- **THEN** the task object preserves the specified priority

### Requirement: Mark Task as Done
The system SHALL allow marking a pending task as completed.

#### Scenario: Complete existing task
- **WHEN** a user requests to complete a task by its ID
- **THEN** the task's status is updated to 'Done'
- **AND** the completion timestamp is recorded (optional but good practice)

#### Scenario: Complete non-existent task
- **WHEN** a user requests to complete a task ID that does not exist
- **THEN** the system returns an error indicating the task was not found

### Requirement: Remove Task
The system SHALL allow permanently removing a task.

#### Scenario: Remove task
- **WHEN** a user requests to remove a task by ID
- **THEN** the task is permanently deleted from the list

### Requirement: Clean Type
The system SHALL allow removing all completed tasks at once.

#### Scenario: Clean completed tasks
- **WHEN** the clean operation is triggered
- **THEN** all tasks with status 'Done' are removed
- **AND** tasks with status 'Pending' remain unchanged
