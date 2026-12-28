package task

import (
	"cmp"
	"context"
	"slices"
	"strings"
)

type Query struct {
	Status, Priority, Tag, Search, Sort string
	Trash                               bool
	Page, Limit                         int
}
type Page struct {
	Tasks []Task `json:"tasks"`
	Total int    `json:"total"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

func validStatus(s string) bool { return slices.Contains([]string{"todo", "in_progress", "done"}, s) }
func priorityRank(p string) int { return 1 + slices.Index([]string{"low", "medium", "high"}, p) }

func (s Service) List(ctx context.Context, q Query) (Page, error) {
	field := strings.TrimPrefix(q.Sort, "-")
	if strings.ContainsRune(q.Search, 0) || strings.ContainsRune(q.Tag, 0) || !slices.Contains([]string{"created_at", "updated_at", "priority"}, field) ||
		q.Page < 1 || q.Limit < 1 || q.Limit > 100 ||
		(q.Status != "" && !validStatus(q.Status)) || (q.Priority != "" && priorityRank(q.Priority) == 0) {
		return Page{}, Invalid
	}
	return s.Store.List(ctx, q)
}

// ListSnapshot is the in-memory reference implementation.
func ListSnapshot(rows []Task, q Query) (Page, error) {
	field := strings.TrimPrefix(q.Sort, "-")
	search := strings.ToLower(q.Search)
	indices := make([]int, 0)
	for i := range rows {
		t := &rows[i]
		if (t.DeletedAt != nil) != q.Trash || (q.Status != "" && q.Status != t.Status) ||
			(q.Priority != "" && q.Priority != t.Priority) ||
			(q.Tag != "" && !slices.ContainsFunc(t.Tags, func(tag string) bool { return strings.EqualFold(strings.TrimSpace(tag), q.Tag) })) ||
			(search != "" && !strings.Contains(strings.ToLower(t.Title), search)) {
			continue
		}
		indices = append(indices, i)
	}
	out := Page{Tasks: []Task{}, Total: len(indices), Page: q.Page, Limit: q.Limit}
	// Check bounds before multiplying to avoid overflow on very large page numbers.
	if out.Total == 0 || q.Page-1 > (out.Total-1)/q.Limit {
		return out, nil
	}
	descending := strings.HasPrefix(q.Sort, "-")
	slices.SortFunc(indices, func(i, j int) int {
		a, b := &rows[i], &rows[j]
		var order int
		switch field {
		case "created_at":
			order = a.CreatedAt.Compare(b.CreatedAt)
		case "updated_at":
			order = a.UpdatedAt.Compare(b.UpdatedAt)
		case "priority":
			order = cmp.Compare(priorityRank(a.Priority), priorityRank(b.Priority))
		}
		if order == 0 {
			order = cmp.Compare(a.ID, b.ID)
		}
		if descending {
			return -order
		}
		return order
	})
	start := (q.Page - 1) * q.Limit
	for _, i := range indices[start:min(start+q.Limit, out.Total)] {
		out.Tasks = append(out.Tasks, rows[i])
	}
	return out, nil
}
