package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync/atomic"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type TaskReader interface {
	Find(id int) (Task, bool)
}

type MemoryStore map[int]Task

func (m MemoryStore) Find(id int) (Task, bool) {
	task, found := m[id]
	return task, found
}

type TaskService struct{ store TaskReader }

func (s TaskService) Get(trace *log.Logger, id int) (Task, bool) {
	trace.Printf("layer=service task_id=%d", id)
	task, found := s.store.Find(id)
	trace.Printf("layer=store found=%t", found)
	return task, found
}

func newHandler(service TaskService) http.Handler {
	var counter atomic.Uint64
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		trace := log.New(log.Writer(), "request_id="+w.Header().Get("X-Request-ID")+" ", 0)
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 {
			trace.Print("layer=handler status=400 reason=invalid_id")
			http.Error(w, "invalid_id", 400)
			return
		}
		task, found := service.Get(trace, id)
		if !found {
			trace.Print("layer=handler status=404 reason=task_not_found")
			http.Error(w, "task_not_found", 404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(task); err != nil {
			trace.Printf("layer=handler write_error=%v", err)
			return
		}
		trace.Print("layer=handler status=200")
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := counter.Add(1)
		w.Header().Set("X-Request-ID", strconv.FormatUint(id, 10))
		log.Printf("request_id=%d method=%s path=%q", id, r.Method, r.URL.Path)
		mux.ServeHTTP(w, r)
		if r.Pattern == "" && r.Method == http.MethodGet {
			log.Printf("request_id=%d layer=router status=404 reason=route_not_found", id)
		}
	})
}

func main() {
	store := MemoryStore{1: {ID: 1, Title: "Learn Go"}}
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", newHandler(TaskService{store})))
}
