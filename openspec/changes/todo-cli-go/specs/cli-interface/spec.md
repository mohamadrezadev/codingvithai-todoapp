# Spec: CLI Interface

## ADDED Requirements

### Requirement: Command Structure
The application SHALL support sub-commands for each major operation.

#### Scenario: Add command
- **WHEN** the user runs `todo add "Buy milk"`
- **THEN** the system invokes the create task logic

#### Scenario: List command
- **WHEN** the user runs `todo list`
- **THEN** the system displays the table of tasks

### Requirement: Priority Flags
The `add` command SHALL accept a flag to set priority.

#### Scenario: Priority flag mapping
- **WHEN** the user provides `--priority high` or `-p high`
- **THEN** the task is created with High priority
- **WHEN** the user provides `--priority medium`
- **THEN** the task is created with Medium priority

### Requirement: Visual Output
The `list` command SHALL display tasks in a formatted table with colors.

#### Scenario: Pending tasks display
- **WHEN** listing pending tasks
- **THEN** the output includes columns: ID, Title, Priority, Created At
- **AND** High priority tasks are displayed in Red
- **AND** Medium priority tasks are displayed in Yellow
- **AND** Done tasks are filtered out by default

#### Scenario: Show all tasks
- **WHEN** the user runs `todo list --all`
- **THEN** both Pending and Done tasks are displayed

### Requirement: Error Reporting
The CLI SHALL report errors to stderr.

#### Scenario: Invalid command
- **WHEN** the user runs an unknown subcommand
- **THEN** an error message "Unknown command" is printed to stderr
- **AND** the exit code is non-zero
