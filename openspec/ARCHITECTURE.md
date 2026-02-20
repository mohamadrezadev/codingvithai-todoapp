# System Architecture

> **⚠️ STATUS: PENDING ANALYSIS**
> *Agent Instructions: This file is currently a template. If this is an existing project, analyze the codebase and fill this file with the actual architecture. If this is a new project, design the architecture based on the first PRD and fill this file.*

---

## 1. High-Level Overview

*(Insert a Mermaid Diagram here showing the system boundaries, users, and external systems)*

```mermaid
graph TD
    User -->|Interaction| System
    System -->|Data| Storage
```

## 2. Core Components

*(List the major subsystems or modules. E.g., Auth Service, Payment Gateway, UI)*

- **Component A:** Description...
- **Component B:** Description...

## 3. Data Flow

*(Describe how data moves through the application. E.g., Request -> Controller -> Service -> DB)*

## 4. Directory Structure Strategy

*(Explain the reasoning behind the folder structure)*

```
/src
  /domain    # Core logic
  /infra     # Database adapters
```

## 5. Technology Stack

- **Language:** (Detect from code or `GUIDELINES.md`)
- **Database:** ...
- **Frameworks:** ...

---

## 🔄 Decision Log (ADR)
*Keep a log of major architectural decisions here.*

- [Date] **Decision:** We chose X because of Y.
