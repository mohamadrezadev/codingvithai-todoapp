# Design: Todo CLI (Go Edition)

## Context
We are building a command-line interface (CLI) tool for task management. The target audience includes developers and terminal power users who prefer keyboard-centric workflows. The tool needs to be fast, lightweight, and capable of persisting data locally.

## Goals / Non-Goals

**Goals:**
*   **Performance:** Fast execution time (<50ms) for standard operations.
*   **Portability:** Single binary executable that works on Linux, macOS, and Windows.
*   **Simplicity:** Minimal dependencies; relies on the Go standard library where possible.
*   **Usability:** Intuitive sub-commands and colored output for better UX.

**Non-Goals:**
*   Cloud synchronization or multi-device support.
*   Graphical User Interface (GUI).
*   Complex task dependencies or project management features.

## Decisions

### 1. Programming Language: Go
*   **Rationale:** Go provides excellent support for CLI tools, produces static binaries, and has fast startup times.
*   **Alternatives:** Rust (steep learning curve), Python (requires runtime).

### 2. Data Persistence: JSON File
*   **Rationale:** JSON is human-readable, easy to debug, and supported natively by Go. The file will be stored at `~/.todo.json`.
*   **Alternatives:** SQLite (overkill for simple lists), CSV (harder to handle nested data if needed later).
*   **Decision:** Use `encoding/json` for serialization.

### 3. CLI Architecture: Standard Library (`flag`)
*   **Rationale:** To maintain the "lightweight" goal and minimize binary size, we will use Go's standard `flag` package with `NewFlagSet` for sub-commands instead of heavy frameworks like Cobra.
*   **Structure:**
    *   `main.go`: Entry point and routing.
    *   `todo/`: Package containing the data model (`Task` struct) and storage logic.
    *   `cmd/`: Package containing handlers for each subcommand (`add`, `list`, etc.).

### 4. Error Handling & Output
*   **Rationale:** Errors will be printed to `stderr` with a non-zero exit code. Success output will go to `stdout`. ANSI escape codes will be used for coloring priorities (e.g., High = Red).

## Risks / Trade-offs

*   **Risk:** Concurrent writes could corrupt the JSON file.
    *   **Mitigation:** The tool is intended for single-user use. We will implement file locking or atomic writes (write to temp file, then rename) to minimize corruption risk.
*   **Risk:** JSON performance with thousands of tasks.
    *   **Mitigation:** For typical usage (notes, daily tasks), the dataset is small. If it grows too large, we can advise archiving (which is out of scope for MVP but good to know).

## Open Questions
*   None at this stage.
