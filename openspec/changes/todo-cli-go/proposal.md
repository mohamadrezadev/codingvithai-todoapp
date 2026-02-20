# Proposal: Todo CLI (Go Edition)

## Why

Developers and terminal power users need a fast, distraction-free way to manage tasks without leaving their command-line environment. Existing GUI or web-based tools require context switching, which breaks flow. A lightweight, single-binary CLI tool solves this by enabling quick note-taking and task prioritization directly from the shell.

## What Changes

*   Implement a new command-line tool named `todo`.
*   add support for sub-commands: `add`, `list`, `do`, `rm`, `clean`.
*   The `add` command will create tasks with optional priority flags (`--priority`/`--p`).
*   The `list` command will display tasks, filterable by status (pending/done).
*   The `do` command will mark tasks as completed.
*   The `rm` command will remove tasks by ID.
*   The `clean` command will remove completed tasks.
*   Data will be persisted in a `.todo.json` file in the user's home directory.
*   Output will use ANSI colors for priorities (High=Red, Medium=Yellow, Low=Green/Default).

## Capabilities

### New Capabilities

- `task-management`: Core business logic for creating, updating, listing, and deleting tasks, including ID generation and timestamping.
- `cli-interface`: Handling command-line arguments, flags, sub-commands, and formatted terminal output (tables, colors).
- `data-persistence`: managing the storage of tasks in a JSON file, including serialization, deserialization, and file permission handling.

### Modified Capabilities

- None

## Impact

*   Introduction of a new Go project structure.
*   Creation of a hidden configuration file (`.todo.json`) in the user's home directory.
*   No external service dependencies; operates entirely locally.
