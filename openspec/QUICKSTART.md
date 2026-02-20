# Quickstart Guide

Get up and running with the OpenSpec Framework in 5 minutes.

## 1. Setup

Ensure you have the `openspec/` folder in your project root.
Open `openspec/GUIDELINES.md` and verify the language and settings match your project (e.g., "Python", "React", "Go").

## 2. Your First Feature

Let's add a simple feature to test the workflow.

**Step 1: Create a PRD**
Create a file named `openspec/prds/001-hello-world.md`:

```markdown
# Feature: Hello World Log

## Description
When the application starts, it should print "Hello, OpenSpec!" to the console log.

## Requirements
- The log must appear on startup.
- It should use the standard logging library defined in GUIDELINES.
```

**Step 2: Command the Agent**
Tell your AI Assistant:
> "I have added a new PRD in `openspec/prds/001-hello-world.md`. Please read it and follow the `openspec/RULES.md` to implement it."

**Step 3: Watch the Process**
The Agent will:
1.  Read the PRD.
2.  Create `openspec/changes/001-hello-world/plan.md`.
3.  Implement the code.
4.  Archive the change.

## 3. Maintenance

- **Changing Rules:** If you want to change how the Agent codes (e.g., verify tests before committing), edit `openspec/GUIDELINES.md`.
- **Changing Behavior:** If you want to change the workflow steps, edit `openspec/RULES.md` (Advanced).

---

**That's it!** You are now using OpenSpec to manage your AI development lifecycle.
