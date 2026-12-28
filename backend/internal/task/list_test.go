package task_test

import (
	"testing"
	"time"

	"github.com/HiuTV/PersonalTask/backend/internal/memory"
	"github.com/HiuTV/PersonalTask/backend/internal/task"
)

func BenchmarkList(b *testing.B) {
	s := task.Service{Store: memory.New()}
	s.Store.Update(b.Context(), 0, func(r task.Records) error {
		for i := 0; i < 100000; i++ {
			row := task.Task{CreatedAt: time.Unix(int64(i), 0), Title: "Check LAN", Status: "todo", Priority: "medium", Tags: []string{"lan"}}
			if i%100 == 0 {
				row.Title = "Check Router"
				row.Tags = []string{"wan"}
			}
			r.Put(row)
		}
		return nil
	})
	for _, c := range []struct {
		name        string
		page        int
		tag, search string
		total       int
	}{
		{"First", 1, "", "", 100000}, {"Deep", 4000, "", "", 100000}, {"Tag", 1, "wan", "", 1000}, {"Search", 1, "", "router", 1000},
	} {
		b.Run(c.name, func(b *testing.B) {
			q := task.Query{Page: c.page, Limit: 20, Sort: "-created_at", Tag: c.tag, Search: c.search}
			for b.Loop() {
				p, err := s.List(b.Context(), q)
				if err != nil || p.Total != c.total || len(p.Tasks) != 20 {
					b.Fatal(err, p.Total)
				}
			}
		})
	}
}
