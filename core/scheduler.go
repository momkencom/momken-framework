package core

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

type ScheduledTask func(context.Context) error

type Task struct {
	Name string
	At   time.Time
	Run  ScheduledTask
}

type Scheduler struct {
	mu    sync.Mutex
	tasks map[string]Task
}

func NewScheduler() *Scheduler {
	return &Scheduler{tasks: make(map[string]Task)}
}

func (s *Scheduler) Schedule(task Task) error {
	if task.Name == "" {
		return fmt.Errorf("task name is required")
	}
	if task.At.IsZero() {
		return fmt.Errorf("task execution time is required")
	}
	if task.Run == nil {
		return fmt.Errorf("task runner cannot be nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tasks[task.Name]; exists {
		return fmt.Errorf("task %q is already scheduled", task.Name)
	}
	s.tasks[task.Name] = task
	return nil
}

func (s *Scheduler) Cancel(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tasks[name]; !exists {
		return false
	}
	delete(s.tasks, name)
	return true
}

// RunDue executes tasks due at or before now in time/name order.
// Due tasks are claimed before execution. A failing task is not retried implicitly;\n// tasks not yet attempted are returned to the queue.
// RunDue executes tasks due at or before now in time/name order.
// A failed task is not retried implicitly; tasks not yet attempted are restored.
func (s *Scheduler) RunDue(ctx context.Context, now time.Time) error {
	s.mu.Lock()
	due := make([]Task, 0)
	for name, task := range s.tasks {
		if !task.At.After(now) {
			due = append(due, task)
			delete(s.tasks, name)
		}
	}
	s.mu.Unlock()
	sort.Slice(due, func(i, j int) bool {
		if due[i].At.Equal(due[j].At) {
			return due[i].Name < due[j].Name
		}
		return due[i].At.Before(due[j].At)
	})
	for i, task := range due {
		if err := ctx.Err(); err != nil {
			s.restore(due[i:])
			return err
		}
		if err := task.Run(ctx); err != nil {
			s.restore(due[i+1:])
			return fmt.Errorf("scheduled task %q: %w", task.Name, err)
		}
	}
	return nil
}

func (s *Scheduler) restore(tasks []Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, task := range tasks {
		if _, exists := s.tasks[task.Name]; !exists {
			s.tasks[task.Name] = task
		}
	}
}
