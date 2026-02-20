# Project Guidelines & Standards

This document contains the specific coding standards, architectural patterns, and development guidelines for this project.

---

## 🏗️ Architecture Rules

### AR-001: Clean Architecture
- Layers should be separate: Model → Storage → Service → UI
- Dependencies only allowed from outer layers to inner layers
- `internal/` for non-exported code

### AR-002: Interface-First Design
- Always define interface first, then implementation
- Each layer should use the interface of the layer below it
- Example: `Storage interface` before `JSONStorage`

### AR-003: Single Responsibility
- Each package has a specific responsibility
- Each file max 300 lines
- Each function max 50 lines

---

## 📝 Coding Rules

### CR-001: Naming Conventions
```go
// Packages: lowercase, single word
package storage

// Exported: PascalCase
type TodoService struct {}

// Unexported: camelCase
func validateInput() {}

// Constants: PascalCase or ALL_CAPS for env
const MaxTodos = 1000
const ENV_DATA_DIR = "TODOAPP_DATA_DIR"
```

### CR-002: Error Handling
```go
// ❌ Don't ignore errors
data, _ := json.Marshal(todo)

// ✅ Always handle errors
data, err := json.Marshal(todo)
if err != nil {
    return fmt.Errorf("marshal todo: %w", err)
}
```

### CR-003: Comments
- Every exported type/function must have a comment
- Comments in English
- Use `// TODO:` for future work

### CR-004: Testing
- Each package must have `_test.go`
- Table-driven tests preferred
- Coverage at least 70%

---

## 📁 File Structure Rules

### FS-001: Directory Layout
```
cmd/           # Entry points only
internal/      # Private packages
  model/       # Data structures
  storage/     # Persistence layer
  service/     # Business logic (optional)
  tui/         # Terminal UI
  cli/         # CLI commands
pkg/           # Public packages (if any)
```

### FS-002: File Naming
- `snake_case.go` for files
- `*_test.go` for tests
- `doc.go` for package documentation

### FS-003: Import Ordering
```go
import (
    // Standard library
    "fmt"
    "time"

    // Third-party
    "github.com/charmbracelet/bubbletea"

    // Internal
    "github.com/user/todoapp/internal/model"
)
```

---

## 🎨 TUI Rules

### TUI-001: Consistent Styling
- Use `styles.go` for all styles
- Colors defined in one place
- Min terminal width: 40 chars

### TUI-002: Keyboard Shortcuts
- `q` or `Ctrl+C`: Exit
- `?`: Show help
- `j/k` or arrows: Navigation
- `Enter`: Confirm/Select
- `Esc`: Cancel/Back

### TUI-003: State Management
- Each view has a separate Model
- Use Msg for communication
- Cmds must be pure

---

## 💾 Storage Rules

### ST-001: Data Integrity
- Atomic writes with temp file
- Backup before every write
- Validation before save

### ST-002: Configuration
- Default path: `~/.todoapp/`
- Changeable via env var
- Config in `config.json`

### ST-003: Data Format
- JSON for simplicity and debug
- Pretty print in development
- Compact in production

---

## 🔄 Git & Workflow Rules

### GW-001: Commit Messages
```
<type>: <subject>

feat: add todo filtering
fix: resolve date parsing issue
refactor: simplify storage layer
docs: update README
test: add storage tests
```

### GW-002: Branch Naming
```
feature/<name>
fix/<issue-number>
refactor/<area>
```

### GW-003: OpenSpec Workflow
1. Always start with `proposal.md`
2. Specs must be written before code
3. Check off tasks after completion
4. Archive after completion

---

## ⚠️ Anti-Patterns (Don't Do)

### AP-001: Global State
```go
// ❌ Don't
var globalTodos []*Todo

// ✅ Do
type App struct {
    storage Storage
}
```

### AP-002: Magic Numbers
```go
// ❌ Don't
if len(todos) > 100 { ... }

// ✅ Do
const MaxDisplayItems = 100
if len(todos) > MaxDisplayItems { ... }
```

### AP-003: Deep Nesting
```go
// ❌ Don't (4+ levels)
if x {
    if y {
        if z {
            if w { ... }
        }
    }
}

// ✅ Do (early return)
if !x { return }
if !y { return }
if !z { return }
if !w { return }
// main logic
```

---

## 📋 Checklist for Each Task

Before completing any task:

- [ ] Code follows above rules
- [ ] Errors are handled
- [ ] Tests are written
- [ ] Comments added
- [ ] `go fmt` run
- [ ] `go vet` passes
