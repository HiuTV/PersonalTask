package task

import (
	"errors"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"
)

type Task struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	DueAt       *time.Time `json:"due_at"`
	Tags        []string   `json:"tags"`
	ParentID    *int       `json:"parent_id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

var (
	Invalid       = errors.New("invalid_input")
	Missing       = errors.New("task_not_found")
	InvalidParent = errors.New("invalid_parent")
	Active        = errors.New("active_subtasks")
	Incomplete    = errors.New("incomplete_subtasks")
	DeletedParent = errors.New("parent_deleted")
	NotDeleted    = errors.New("task_not_deleted")
)

// Store serializes each operation. Treat all returned values as immutable.
type Store interface {
	View(func(Records))
	Update(func(Records) error) error
}
type Records interface {
	Get(int) (Task, bool)
	All() []Task
	Put(Task) Task
}
type Service struct{ Store Store }

func (s Service) Get(id int) (t Task, err error) {
	s.Store.View(func(r Records) {
		var ok bool
		t, ok = r.Get(id)
		if !ok || t.DeletedAt != nil {
			err = Missing
		}
	})
	return
}

// Validate before writing. Parent and child are published under the same lock.
func save(r Records, t Task, restore bool) (Task, error) {
	t.Title = strings.TrimSpace(t.Title)
	if t.Title == "" || !validStatus(t.Status) || priorityRank(t.Priority) == 0 || t.Tags == nil {
		return Task{}, Invalid
	}
	if utf8.RuneCountInString(t.Title) > 200 || utf8.RuneCountInString(t.Description) > 5000 || len(t.Tags) > 20 {
		return Task{}, Invalid
	}
	for _, tag := range t.Tags {
		if strings.TrimSpace(tag) == "" || utf8.RuneCountInString(tag) > 40 {
			return Task{}, Invalid
		}
	}
	if t.DueAt != nil {
		d := t.DueAt.UTC()
		t.DueAt = &d
	}
	now := time.Now().UTC()
	if t.ParentID != nil {
		p, ok := r.Get(*t.ParentID)
		if restore && ok && p.DeletedAt != nil {
			return Task{}, DeletedParent
		}
		if !ok || p.DeletedAt != nil || p.ParentID != nil {
			return Task{}, InvalidParent
		}
		if p.Status == "done" && t.Status != "done" {
			p.Status = "in_progress"
			p.UpdatedAt = now
			r.Put(p)
		}
	} else if t.Status == "done" {
		for _, c := range r.All() {
			if childOf(c, t.ID) && c.Status != "done" {
				return Task{}, Incomplete
			}
		}
	}
	if t.ID == 0 {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	return r.Put(t), nil
}
func childOf(c Task, id int) bool {
	return c.DeletedAt == nil && c.ParentID != nil && *c.ParentID == id
}

// Edit applies a validated partial update to a copy of the current task.
type Edit func(*Task) error

func (s Service) Write(id int, edit Edit, restore bool) (out Task, err error) {
	err = s.Store.Update(func(r Records) error {
		t := Task{Priority: "medium", Status: "todo", Tags: []string{}}
		if id != 0 {
			old, ok := r.Get(id)
			if !ok || (!restore && old.DeletedAt != nil) {
				return Missing
			}
			if restore && old.DeletedAt == nil {
				return NotDeleted
			}
			t = old
			t.DeletedAt = nil
		}
		if edit != nil {
			if e := edit(&t); e != nil {
				return e
			}
		}
		var e error
		if id != 0 && !restore {
			old, _ := r.Get(id)
			t.Title = strings.TrimSpace(t.Title)
			if reflect.DeepEqual(t, old) {
				out = old
				return nil
			}
		}
		out, e = save(r, t, restore)
		return e
	})
	return
}
func (s Service) Delete(id int) error {
	return s.Store.Update(func(r Records) error {
		t, ok := r.Get(id)
		if !ok || t.DeletedAt != nil {
			return Missing
		}
		if t.ParentID == nil {
			for _, c := range r.All() {
				if childOf(c, id) {
					return Active
				}
			}
		}
		now := time.Now().UTC()
		t.DeletedAt = &now
		t.UpdatedAt = now
		r.Put(t)
		return nil
	})
}
