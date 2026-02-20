# Product Requirement Documents (PRDs)

This directory contains the high-level Product Requirement Documents (PRDs) provided by the user.

## Workflow

1.  **User adds a PRD:** The user places a new markdown file here (e.g., `feature-xyz.md`) describing a desired feature or change.
2.  **Agent analyzes PRD:** The AI agent reads the PRD to understand the business requirements.
3.  **Agent creates a Change:** Based on the PRD, the agent creates a new implementation plan in `openspec/changes/`.
4.  **Agent updates Specs:** The agent updates the technical specifications in `openspec/specs/` to reflect the new requirements.
5.  **Implementation:** The agent breaks the work into tasks (inside the change folder) and implements the code.

## File Naming Convention

Please use descriptive names for PRD files:
- `001-initial-setup.md`
- `002-user-authentication.md`
- `feature-dark-mode.md`
