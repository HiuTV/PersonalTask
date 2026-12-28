package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/HiuTV/PersonalTask/backend/internal/task"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"unicode/utf8"
)

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write response", "err", err)
	}
}
func fail(w http.ResponseWriter, status int, code string) {
	if state, ok := w.(*response); ok {
		state.reason = code
	}
	reply(w, status, map[string]any{"error": map[string]string{"code": code, "request_id": w.Header().Get("X-Request-ID")}})
}
func domainError(w http.ResponseWriter, err error) {
	switch err {
	case tooLarge:
		fail(w, 413, err.Error())
	case unsupported:
		fail(w, 415, err.Error())
	case task.Unavailable:
		fail(w, 503, err.Error())
	case task.Missing:
		fail(w, 404, err.Error())
	case task.Invalid, task.InvalidParent:
		fail(w, 400, err.Error())
	case task.Active, task.Incomplete, task.DeletedParent, task.NotDeleted:
		fail(w, 409, err.Error())
	default:
		fail(w, 500, "internal_error")
	}
}

const maxBody = 1 << 20

var tooLarge = errors.New("body_too_large")
var unsupported = errors.New("unsupported_media_type")

// Decode before acquiring the store lock. Only due_at and parent_id are nullable.
func input(w http.ResponseWriter, r *http.Request, create bool) (task.Edit, error) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return nil, unsupported
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	var sizeErr *http.MaxBytesError
	if errors.As(err, &sizeErr) {
		return nil, tooLarge
	}
	var fields map[string]json.RawMessage
	if err != nil || !utf8.Valid(body) || json.Unmarshal(body, &fields) != nil || len(fields) == 0 {
		return nil, task.Invalid
	}
	var v task.Task
	for k, b := range fields {
		var dst any
		switch k {
		case "title":
			dst = &v.Title
		case "description":
			dst = &v.Description
		case "status":
			dst = &v.Status
		case "priority":
			dst = &v.Priority
		case "due_at":
			dst = &v.DueAt
		case "tags":
			dst = &v.Tags
		case "parent_id":
			if !create {
				return nil, task.Invalid
			}
			dst = &v.ParentID
		default:
			return nil, task.Invalid
		}
		if string(b) == "null" && k != "due_at" && k != "parent_id" {
			return nil, task.Invalid
		}
		if json.Unmarshal(b, dst) != nil {
			return nil, task.Invalid
		}
	}
	return func(t *task.Task) error {
		if fields["title"] != nil {
			t.Title = v.Title
		}
		if fields["description"] != nil {
			t.Description = v.Description
		}
		if fields["priority"] != nil {
			t.Priority = v.Priority
		}
		if fields["status"] != nil {
			t.Status = v.Status
		}
		if fields["due_at"] != nil {
			t.DueAt = v.DueAt
		}
		if fields["tags"] != nil {
			t.Tags = v.Tags
		}
		if create {
			t.ParentID = v.ParentID
		}
		return nil
	}, nil
}
func New(s task.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) { reply(w, 200, map[string]string{"status": "OK"}) })
	mux.HandleFunc("GET /api/dashboard/summary", func(w http.ResponseWriter, r *http.Request) {
		stats, err := s.Store.Summary(r.Context())
		if err != nil {
			domainError(w, err)
			return
		}
		reply(w, 200, stats)
	})
	mux.HandleFunc("GET /api/tasks", func(w http.ResponseWriter, r *http.Request) {
		query, err := parseList(r.URL.RawQuery)
		if err != nil {
			fail(w, 400, "invalid_query")
			return
		}
		page, err := s.List(r.Context(), query)
		if err != nil {
			if err == task.Invalid {
				fail(w, 400, "invalid_query")
			} else {
				domainError(w, err)
			}
			return
		}
		reply(w, 200, page)
	})
	handle := func(w http.ResponseWriter, r *http.Request) {
		var id int
		var err error
		if raw := r.PathValue("id"); raw != "" {
			id, err = strconv.Atoi(raw)
			if err != nil || id < 1 {
				fail(w, 400, "invalid_id")
				return
			}
		}
		var t task.Task
		switch r.Method {
		case "GET", "HEAD":
			t, err = s.Get(r.Context(), id)
		case "DELETE":
			if err = s.Delete(r.Context(), id); err == nil {
				w.WriteHeader(204)
				return
			}
		default:
			restore := r.Method == "POST" && id != 0
			var edit task.Edit
			if !restore {
				edit, err = input(w, r, id == 0)
			}
			if err == nil {
				t, err = s.Write(r.Context(), id, edit, restore)
			}
		}
		if err != nil {
			domainError(w, err)
			return
		}
		if id == 0 {
			w.Header().Set("Location", "/api/tasks/"+strconv.Itoa(t.ID))
			reply(w, 201, t)
			return
		}
		reply(w, 200, t)
	}
	for _, pattern := range []string{"POST /api/tasks", "GET /api/tasks/{id}", "PATCH /api/tasks/{id}", "DELETE /api/tasks/{id}", "POST /api/tasks/{id}/restore"} {
		mux.HandleFunc(pattern, handle)
	}
	for path, allow := range map[string]string{
		"/api/dashboard/summary":  "GET, HEAD",
		"/api/health":             "GET, HEAD",
		"/api/tasks":              "GET, HEAD, POST",
		"/api/tasks/{id}":         "DELETE, GET, HEAD, PATCH",
		"/api/tasks/{id}/restore": "POST",
	} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Allow", allow)
			fail(w, 405, "method_not_allowed")
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fail(w, 404, "route_not_found") })
	return observe(mux)
}
