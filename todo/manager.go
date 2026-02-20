package todo

import (
	"fmt"
	"time"
)

type Manager struct {
	Tasks []Task
}

func NewManager(tasks []Task) *Manager {
	return &Manager{Tasks: tasks}
}

func (m *Manager) NextID() int {
	maxID := 0
	for _, t := range m.Tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}

func (m *Manager) Add(title string, priority Priority) *Task {
	t := NewTask(title, priority)
	t.ID = m.NextID()
	m.Tasks = append(m.Tasks, *t)
	return t
}

func (m *Manager) Complete(id int) error {
	for i, t := range m.Tasks {
		if t.ID == id {
			m.Tasks[i].Done = true
			now := time.Now()
			m.Tasks[i].CompletedAt = &now
			return nil
		}
	}
	return fmt.Errorf("task with ID %d not found", id)
}

func (m *Manager) Remove(id int) error {
	for i, t := range m.Tasks {
		if t.ID == id {
			m.Tasks = append(m.Tasks[:i], m.Tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("task with ID %d not found", id)
}

func (m *Manager) Clean() int {
	var kept []Task
	removedCount := 0
	for _, t := range m.Tasks {
		if !t.Done {
			kept = append(kept, t)
		} else {
			removedCount++
		}
	}
	m.Tasks = kept
	return removedCount
}
