package httpapi

import (
	"encoding/json"
	"github.com/HiuTV/PersonalTask/backend/internal/memory"
	"github.com/HiuTV/PersonalTask/backend/internal/task"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func api() http.Handler { return New(task.Service{Store: memory.New()}) }
func call(h http.Handler, m, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(m, "/api/tasks"+path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	h.ServeHTTP(w, r)
	return w
}
func TestRules(t *testing.T) {
	h := api()
	check := func(m, path, body string, status int, part string) {
		t.Helper()
		w := call(h, m, path, body)
		if w.Code != status || !strings.Contains(w.Body.String(), part) {
			t.Fatalf("%s %s: %d %s", m, path, w.Code, w.Body.String())
		}
	}
	check("POST", "", "{}", 400, "invalid_input")
	check("POST", "", `{"title":"WAN","status":"done"}`, 201, `"id":1`)
	check("POST", "", `{"title":"Test","parent_id":1}`, 201, `"id":2`)
	check("GET", "/1", "", 200, `"status":"in_progress"`)
	check("POST", "", `{"title":"Sub","parent_id":2}`, 400, "invalid_parent")
	check("PATCH", "/1", `{"status":"done"}`, 409, "incomplete_subtasks")
	check("PATCH", "/2", `{"status":"done"}`, 200, "done")
	check("PATCH", "/1", `{"status":"done"}`, 200, "done")
	check("DELETE", "/1", "", 409, "active_subtasks")
	check("PATCH", "/2", `{"status":"todo","priority":"invalid"}`, 400, "invalid_input")
	check("GET", "/1", "", 200, `"status":"done"`)
	check("PATCH", "/2", `{"status":"todo"}`, 200, "todo")
	check("GET", "/1", "", 200, `"status":"in_progress"`)
	check("DELETE", "/2", "", 204, "")
	check("PATCH", "/1", `{"status":"done"}`, 200, "done")
	check("DELETE", "/1", "", 204, "")
	check("GET", "/1", "", 404, "task_not_found")
	check("GET", "?trash=true", "", 200, `"total":2`)
	check("POST", "/2/restore", "", 409, "parent_deleted")
	check("POST", "/1/restore", "", 200, "done")
	check("POST", "/2/restore", "", 200, `"parent_id":1`)
	check("GET", "/1", "", 200, `"status":"in_progress"`)
}
func TestConcurrentDeleteCreate(t *testing.T) {
	for range 50 {
		h := api()
		call(h, "POST", "", `{"title":"parent"}`)
		start := make(chan struct{})
		deleted, created := make(chan int, 1), make(chan int, 1)
		go func() { <-start; deleted <- call(h, "DELETE", "/1", "").Code }()
		go func() { <-start; created <- call(h, "POST", "", `{"title":"child","parent_id":1}`).Code }()
		close(start)
		d, c := <-deleted, <-created
		var result struct{ Tasks []task.Task }
		if err := json.Unmarshal(call(h, "GET", "", "").Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if !(d == 204 && c == 400 && len(result.Tasks) == 0 || d == 409 && c == 201 && len(result.Tasks) == 2) {
			t.Fatalf("delete=%d create=%d tasks=%v", d, c, result.Tasks)
		}
	}
}
