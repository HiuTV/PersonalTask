package memory

import (
	"github.com/HiuTV/PersonalTask/backend/internal/task"
	"sync"
)

type records struct {
	next  int
	items map[int]task.Task
}

func (r *records) Get(id int) (task.Task, bool) { t, ok := r.items[id]; return t, ok }
func (r *records) Put(t task.Task) task.Task {
	if t.ID == 0 {
		r.next++
		t.ID = r.next
	}
	r.items[t.ID] = t
	return t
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

func New() *Store                          { return &Store{data: records{items: make(map[int]task.Task)}} }
func (s *Store) View(f func(task.Records)) { s.mu.RLock(); defer s.mu.RUnlock(); f(&s.data) }
func (s *Store) Update(f func(task.Records) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return f(&s.data)
}
