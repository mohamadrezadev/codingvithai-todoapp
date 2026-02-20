# Spec: Data Persistence

## ADDED Requirements

### Requirement: File Storage
The system SHALL persist tasks to a JSON file.

#### Scenario: Save to file
- **WHEN** a task is added or modified
- **THEN** the entire list of tasks is serialized to JSON
- **AND** written to `~/.todo.json` (or OS equivalent)

#### Scenario: Load from file
- **WHEN** the application starts
- **THEN** it attempts to read `~/.todo.json`
- **AND** deserializes the content into memory
- **AND** creates a new file if one does not exist

### Requirement: File Permissions
The system SHALL ensure the data file is secure.

#### Scenario: Set permissions on create
- **WHEN** creating the `.todo.json` file for the first time
- **THEN** the file permissions are set to strictly read/write for the owner only (e.g., 0600 on Unix)
