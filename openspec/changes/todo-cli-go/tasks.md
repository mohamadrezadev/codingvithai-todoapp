# Tasks: Todo CLI (Go Edition)

## 1. Project Initialization

- [x] 1.1 Create project structure (cmd/todo, todo/)
- [x] 1.2 Initialize Go module (go mod init todo-cli)
- [x] 1.3 Create main.go entry point

## 2. Core Logic

- [x] 2.1 Define Task struct and Priority constants in `todo/item.go`
- [x] 2.2 Implement Task creation logic (Title, Priority, CreatedAt)
- [x] 2.3 Implement file operations (Load/Save) in `todo/storage.go`
- [x] 2.4 Implement Add, Complete, Remove operations in business logic

## 3. CLI Commands

- [x] 3.1 Implement `add` command with flags parsing
- [x] 3.2 Implement `list` command with formatted table output and colors
- [x] 3.3 Implement `do` command to complete tasks
- [x] 3.4 Implement `rm` command to delete tasks
- [x] 3.5 Implement `clean` command to remove completed tasks
- [x] 3.6 Wire up subcommands in `main.go`

## 4. Verification

- [x] 4.1 Verify all scenarios from specs (Create, Complete, Remove, Persist)
- [x] 4.2 Verify error handling (invalid IDs, missing file)
- [x] 4.3 Check cross-platform compilation
