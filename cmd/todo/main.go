package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"time"
	"todo-cli/todo"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	storagePath, err := todo.GetStoragePath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting storage path: %v\n", err)
		os.Exit(1)
	}

	tasks, err := todo.LoadTasks(storagePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading tasks: %v\n", err)
		os.Exit(1)
	}

	manager := todo.NewManager(tasks)

	switch os.Args[1] {
	case "add":
		handleAdd(manager, storagePath)
	case "list":
		handleList(manager)
	case "do":
		handleDo(manager, storagePath)
	case "rm":
		handleRm(manager, storagePath)
	case "clean":
		handleClean(manager, storagePath)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: todo <command> [arguments]")
	fmt.Println("Commands:")
	fmt.Println("  add   Add a new task")
	fmt.Println("  list  List tasks")
	fmt.Println("  do    Mark task as done")
	fmt.Println("  rm    Remove a task")
	fmt.Println("  clean Remove completed tasks")
}

func handleAdd(m *todo.Manager, path string) {
	addCmd := flag.NewFlagSet("add", flag.ExitOnError)
	priority := addCmd.String("priority", "low", "Priority: low, medium, high")
	addCmd.StringVar(priority, "p", "low", "Priority (shorthand)")

	addCmd.Parse(os.Args[2:])

	if addCmd.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Error: Task title is required")
		fmt.Println("Usage: todo add [flags] \"Task Title\"")
		addCmd.PrintDefaults()
		os.Exit(1)
	}

	title := addCmd.Arg(0)
	p := todo.Priority(*priority)

	validPriority := false
	switch p {
	case todo.PriorityLow, todo.PriorityMedium, todo.PriorityHigh:
		validPriority = true
	}
	if !validPriority {
		p = todo.PriorityLow
	}

	task := m.Add(title, p)
	if err := todo.SaveTasks(path, m.Tasks); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving tasks: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Task added: %d - %s [%s]\n", task.ID, task.Title, task.Priority)
}

func handleList(m *todo.Manager) {
	listCmd := flag.NewFlagSet("list", flag.ExitOnError)
	all := listCmd.Bool("all", false, "Show all tasks (including done)")
	listCmd.Parse(os.Args[2:])

	fmt.Printf("%-3s  %-20s  %-10s  %-10s  %s\n", "ID", "Title", "Priority", "Status", "Created")

	for _, t := range m.Tasks {
		if !*all && t.Done {
			continue
		}

		status := "Pending"
		if t.Done {
			status = "Done"
		}

		fmt.Printf("%-3d  %-20s  %-10s  %-10s  %s\n",
			t.ID, t.Title, t.Priority, status, t.CreatedAt.Format(time.RFC822))
	}
}

func handleDo(m *todo.Manager, path string) {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Error: Task ID required")
		fmt.Println("Usage: todo do <id>")
		os.Exit(1)
	}

	id, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: Invalid ID")
		os.Exit(1)
	}

	if err := m.Complete(id); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := todo.SaveTasks(path, m.Tasks); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving tasks: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Task %d marked as done.\n", id)
}

func handleRm(m *todo.Manager, path string) {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Error: Task ID required")
		fmt.Println("Usage: todo rm <id>")
		os.Exit(1)
	}

	id, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: Invalid ID")
		os.Exit(1)
	}

	if err := m.Remove(id); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := todo.SaveTasks(path, m.Tasks); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving tasks: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Task %d removed.\n", id)
}

func handleClean(m *todo.Manager, path string) {
	count := m.Clean()
	if count == 0 {
		fmt.Println("No completed tasks to remove.")
		return
	}

	if err := todo.SaveTasks(path, m.Tasks); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving tasks: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Removed %d completed tasks.\n", count)
}
