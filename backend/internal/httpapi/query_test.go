package httpapi

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HiuTV/PersonalTask/backend/internal/memory"
	"github.com/HiuTV/PersonalTask/backend/internal/task"
)

func TestListQuery(t *testing.T) {
	store := memory.New()
	now := time.Now()
	store.Update(t.Context(), 0, func(r task.Records) error {
		for i := 1; i <= 6; i++ {
			row := task.Task{Title: "Điện", Tags: []string{"WAN"}, Status: "todo", Priority: "high", CreatedAt: now, UpdatedAt: now}
			switch i {
			case 2:
				row.Status = "done"
			case 3:
				row.Priority = "low"
			case 4:
				row.Tags = []string{"WAN2"}
			case 5:
				row.Title = "LAN"
			case 6:
				row.DeletedAt = &now
			}
			r.Put(row)
		}
		return nil
	})
	h := New(task.Service{Store: store})
	for _, c := range []struct {
		query              string
		total, page, limit int
		ids                []int
	}{
		{"", 5, 1, 20, []int{5, 4, 3, 2, 1}},
		{"?status=todo&priority=high&tag=wan&q=ĐIỆN", 1, 1, 20, []int{1}},
		{"?trash=true", 1, 1, 20, []int{6}},
		{"?sort=priority", 5, 1, 20, []int{3, 1, 2, 4, 5}},
		{"?sort=-updated_at&page=2&limit=2", 5, 2, 2, []int{3, 2}},
		{"?page=9223372036854775807", 5, 9223372036854775807, 20, []int{}},
		{"?q=xyz", 0, 1, 20, []int{}},
	} {
		w := call(h, "GET", c.query, "")
		var p task.Page
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &p) != nil || p.Tasks == nil || p.Total != c.total || p.Page != c.page || p.Limit != c.limit {
			t.Fatalf("%s %s", c.query, w.Body)
		}
		var ids []int
		for _, row := range p.Tasks {
			ids = append(ids, row.ID)
		}
		if !slices.Equal(ids, c.ids) {
			t.Fatalf("%s got %v want %v", c.query, ids, c.ids)
		}
	}
	for _, q := range []string{"q=", "page=0", "limit=101", "page=x", "sort=name", "status=x", "priority=x", "trash=1", "tag=a&tag=b", "unknown=a", "q=%ZZ"} {
		w := call(h, "GET", "?"+q, "")
		if w.Code != 400 || !strings.Contains(w.Body.String(), "invalid_query") {
			t.Fatalf("%s %s", q, w.Body)
		}
	}
}
