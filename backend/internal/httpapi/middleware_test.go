package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidation(t *testing.T) {
	h := api()
	for _, tc := range []struct {
		method, path, body string
		status             int
		code               string
	}{
		{"POST", "", "x", 400, "invalid_input"},
		{"POST", "", `{"title":"a","owner_id":1}`, 400, "invalid_input"},
		{"POST", "", `{"title":"` + strings.Repeat("ệ", 200) + `"}`, 201, ""},
		{"POST", "", `{"title":"` + strings.Repeat("ệ", 201) + `"}`, 400, "invalid_input"},
		{"POST", "", `{"title":"a","description":"` + strings.Repeat("x", 5001) + `"}`, 400, "invalid_input"},
		{"POST", "", `{"title":"a","tags":[" "]}`, 400, "invalid_input"},
		{"POST", "", `{"title":"a","tags":["` + strings.Repeat("x", 41) + `"]}`, 400, "invalid_input"},
		{"POST", "", `{"title":"a","tags":[` + strings.Repeat(`"x",`, 20) + `"x"]}`, 400, "invalid_input"},
		{"POST", "", strings.Repeat("x", maxBody+1), 413, "body_too_large"},
		{"POST", "", "", 415, "unsupported_media_type"},
		{"GET", "/1/unknown", "", 404, "route_not_found"},
		{"GET", "/99", "", 404, "task_not_found"},
		{"PUT", "/1", "", 405, "method_not_allowed"},
	} {
		w := call(h, tc.method, tc.path, tc.body)
		if w.Code != tc.status {
			t.Fatalf("%s %s expected %d got %d", tc.method, tc.path, tc.status, w.Code)
		}
		if w.Code == 405 && w.Header().Get("Allow") == "" {
			t.Fatal("missing Allow")
		}
		if tc.code != "" {
			verifyError(t, w, tc.code)
		}
	}
}
func verifyError(t *testing.T, w *httptest.ResponseRecorder, code string) {
	t.Helper()
	id := w.Header().Get("X-Request-ID")
	var body struct{ Error map[string]string }
	if id == "" || w.Header().Get("Content-Type") != "application/json" || json.Unmarshal(w.Body.Bytes(), &body) != nil || body.Error["request_id"] != id || body.Error["code"] != code {
		t.Fatalf("invalid response: %s", w.Body)
	}
}
func TestRecovery(t *testing.T) {
	old := slog.Default()
	defer slog.SetDefault(old)
	var logs bytes.Buffer
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	h := observe(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("private-data") }))
	w := call(h, "POST", "?value=private-data", "private-data")
	verifyError(t, w, "internal_error")
	if w.Code != 500 || strings.Contains(logs.String()+w.Body.String(), "private-data") || !strings.Contains(logs.String(), w.Header().Get("X-Request-ID")) {
		t.Fatal("unexpected panic handling")
	}
}
func TestAbortAfterWrite(t *testing.T) {
	defer func() {
		if recover() != http.ErrAbortHandler {
			t.Error("expected aborted response")
		}
	}()
	h := observe(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200); panic("after write") }))
	call(h, "GET", "", "")
}
