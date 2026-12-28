package memory

import (
	"context"
	"github.com/HiuTV/PersonalTask/backend/internal/task"
	"sync"
)

type records struct {
	next  int
	items map[int]task.Task
}

func (r *records) Get(id int) (task.Task, error) {
	t, ok := r.items[id]
	if !ok {
		return t, task.Missing
	}
	return t, nil
}
func (r *records) Put(t task.Task) (task.Task, error) {
	if t.ID == 0 {
		r.next++
		t.ID = r.next
	}
	r.items[t.ID] = t
	return t, nil
}
func (r *records) All() []task.Task {
	all := make([]task.Task, 0, len(r.items))
	for _, t := range r.items {
		all = append(all, t)
	}
	return all
}

type Store struct {
	mu   sync.RWMutex
	data records
}

func New() *Store { return &Store{data: records{items: make(map[int]task.Task)}} }
func (r *records) HasChildren(id int, incompleteOnly bool) (bool, error) {
	for _, c := range r.items {
		if task.ChildOf(c, id) && (!incompleteOnly || c.Status != "done") {
			return true, nil
		}
	}
	return false, nil
}
func (s *Store) Get(_ context.Context, id int) (task.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.Get(id)
}
func (s *Store) List(_ context.Context, q task.Query) (task.Page, error) {
	s.mu.RLock()
	rows := s.data.All()
	s.mu.RUnlock()
	return task.ListSnapshot(rows, q)
}
func (s *Store) Update(_ context.Context, _ int, f func(task.Records) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return f(&s.data)
}

func (s *Store) Summary(_ context.Context) (task.Summary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var counts task.Summary
	for _, t := range s.data.items {
		if t.DeletedAt != nil {
			continue
		}
		counts.Total++
		switch t.Status {
		case "todo":
			counts.Todo++
		case "in_progress":
			counts.InProgress++
		case "done":
			counts.Done++
		}
	}
	return counts, nil
}
