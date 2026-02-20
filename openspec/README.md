# OpenSpec Framework

**The Interface Between Human Vision and AI Execution.**

OpenSpec is a lightweight, markdown-based framework designed to structure the collaboration between human product owners and AI coding agents. It provides a standardized directory structure and workflow that transforms vague requests into robust, well-architected software.

---

## 🚀 Why Use OpenSpec?

- **Standardized Context:** No more pasting the same prompts repeatedly. The `openspec/` folder contains the entire project context (Rules, Architecture, Specs).
- **Agent Autonomy:** By defining a clear workflow (Plan → Spec → Code), AI agents can work autonomously on complex tasks without constant hand-holding.
- **Documentation as Code:** The framework forces documentation to stay in sync with code, because the Agent *must* update the specs to write the code.
- **Project Agnostic:** Works with any language (Go, Python, JS, etc.) by simply configuring the `GUIDELINES.md`.

---

## 📂 The Framework Structure

To use OpenSpec, simply drop this `openspec/` folder into the root of your project.

```
project-root/
└── openspec/
    ├── AGENT.md          # 🧠 The "Brain". Defines the Agent's persona and logic.
    ├── RULES.md          # ⚖️ The "Law". The workflow rules the Agent must follow.
    ├── GUIDELINES.md     # 📏 The "Standard". Tech stack, coding style, and patterns.
    ├── ARCHITECTURE.md   # 🏛️ The "Blueprint". High-level system design.
    ├── prds/             # 📥 Input: You put feature requests here.
    ├── specs/            # 📘 Memory: The current technical state of the system.
    └── changes/          # 🏗️ Workspace: Where the Agent plans and executes work.
        ├── archive/      # 📜 History: Completed features and decisions.
        └── ...           # 🚧 Active tasks.
```

---

## 🛠️ Installation & Setup

1.  **Copy the `openspec/` folder** to your project root.
2.  **Customize `GUIDELINES.md`**:
    - Set your tech stack (e.g., "Python/Django" instead of "Go").
    - Define your coding standards.
3.  **Customize `ARCHITECTURE.md`**:
    - Describe your high-level system components.
4.  **Start coding with AI**:
    - Create your first PRD in `openspec/prds/`.

---

## 🔄 The Workflow (How it Works)

OpenSpec enforces a strict cycle to ensure quality:

1.  **Define (User):** You create a file in `openspec/prds/` (e.g., `user-auth.md`).
2.  **Plan (Agent):** The Agent reads the PRD and creates a plan in `openspec/changes/`.
3.  **Spec (Agent):** The Agent updates `openspec/specs/` to define the *new* truth.
4.  **Implement (Agent):** The Agent writes code to match the Specs.
5.  **Verify & Archive:** The Agent moves the plan to `openspec/changes/archive/`.

---

## 🧩 Modularity

OpenSpec is designed to be a "plug-in" framework for your AI coding assistant.
- **Project Specifics:** Kept in `GUIDELINES.md` and `ARCHITECTURE.md`.
- **Agent Logic:** Kept in `AGENT.md` and `RULES.md` (Standard across projects).

---

## 📄 License

OpenSpec is open-source and released under the MIT License. Feel free to use it in any project.

