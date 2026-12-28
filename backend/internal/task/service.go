package task

import (
	"context"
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
	Unavailable   = errors.New("database_unavailable")
	Invalid       = errors.New("invalid_input")
	Missing       = errors.New("task_not_found")
	InvalidParent = errors.New("invalid_parent")
	Active        = errors.New("active_subtasks")
	Incomplete    = errors.New("incomplete_subtasks")
	DeletedParent = errors.New("parent_deleted")
	NotDeleted    = errors.New("task_not_deleted")
)

type Summary struct {
	Total      int `json:"total"`
	Todo       int `json:"todo"`
	InProgress int `json:"in_progress"`
	Done       int `json:"done"`
}

// Update runs a single operation under a memory lock or database transaction.
type Store interface {
	Summary(context.Context) (Summary, error)
	Get(context.Context, int) (Task, error)
	List(context.Context, Query) (Page, error)
	Update(context.Context, int, func(Records) error) error
}
type Records interface {
	Get(int) (Task, error)
	HasChildren(id int, incompleteOnly bool) (bool, error)
	Put(Task) (Task, error)
}
type Service struct{ Store Store }

func (s Service) Get(ctx context.Context, id int) (Task, error) {
	t, err := s.Store.Get(ctx, id)
	if err == nil && t.DeletedAt != nil {
		return Task{}, Missing
	}
	return t, err
}

// Validate before writing. Parent and child are published under the same lock.
func save(r Records, t Task, restore bool) (Task, error) {
	if strings.ContainsRune(t.Title, 0) || strings.ContainsRune(t.Description, 0) || t.Title == "" || !validStatus(t.Status) || priorityRank(t.Priority) == 0 || t.Tags == nil {
		return Task{}, Invalid
	}
	if utf8.RuneCountInString(t.Title) > 200 || utf8.RuneCountInString(t.Description) > 5000 || len(t.Tags) > 20 {
		return Task{}, Invalid
	}
	for _, tag := range t.Tags {
		if strings.ContainsRune(tag, 0) || strings.TrimSpace(tag) == "" || utf8.RuneCountInString(tag) > 40 {
			return Task{}, Invalid
		}
	}
	now := time.Now().UTC()
	if t.ParentID != nil {
		p, err := r.Get(*t.ParentID)
		if err == Missing {
			return Task{}, InvalidParent
		}
		if err != nil {
			return Task{}, err
		}
		if restore && p.DeletedAt != nil {
			return Task{}, DeletedParent
		}
		if p.DeletedAt != nil || p.ParentID != nil {
			return Task{}, InvalidParent
		}
		if p.Status == "done" && t.Status != "done" {
			p.Status = "in_progress"
			p.UpdatedAt = now
			if _, err = r.Put(p); err != nil {
				return Task{}, err
			}
		}
	} else if t.Status == "done" && t.ID != 0 {
		any, err := r.HasChildren(t.ID, true)
		if err != nil {
			return Task{}, err
		}
		if any {
			return Task{}, Incomplete
		}
	}
	if t.ID == 0 {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	return r.Put(t)
}
func ChildOf(c Task, id int) bool {
	return c.DeletedAt == nil && c.ParentID != nil && *c.ParentID == id
}

// Edit applies a validated partial update to a copy of the current task.
type Edit func(*Task) error

func (s Service) Write(ctx context.Context, id int, edit Edit, restore bool) (out Task, err error) {
	err = s.Store.Update(ctx, id, func(r Records) error {
		t := Task{Priority: "medium", Status: "todo", Tags: []string{}}
		var old Task
		if id != 0 {
			var readErr error
			old, readErr = r.Get(id)
			if readErr != nil {
				return readErr
			}
			if !restore && old.DeletedAt != nil {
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
		t.Title = strings.TrimSpace(t.Title)
		if t.DueAt != nil {
			// Match PostgreSQL timestamptz precision before comparing a retried PATCH.
			due := t.DueAt.UTC().Truncate(time.Microsecond)
			t.DueAt = &due
		}
		if id != 0 && !restore {
			if reflect.DeepEqual(t, old) {
				out = old
				return nil
			}
		}
		var e error
		out, e = save(r, t, restore)
		return e
	})
	return
}
func (s Service) Delete(ctx context.Context, id int) error {
	return s.Store.Update(ctx, id, func(r Records) error {
		t, err := r.Get(id)
		if err != nil {
			return err
		}
		if t.DeletedAt != nil {
			return Missing
		}
		if t.ParentID == nil {
			any, err := r.HasChildren(id, false)
			if err != nil {
				return err
			}
			if any {
				return Active
			}
		}
		now := time.Now().UTC()
		t.DeletedAt = &now
		t.UpdatedAt = now
		_, err = r.Put(t)
		return err
	})
}
