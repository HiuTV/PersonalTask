package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

type response struct {
	http.ResponseWriter
	status int
	reason string
}

func (w *response) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (w *response) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		start := time.Now()
		var buf [16]byte
		rand.Read(buf[:])
		id := hex.EncodeToString(buf[:])
		w := &response{ResponseWriter: out}
		w.Header().Set("X-Request-ID", id)
		defer func() {
			p := recover()
			if p != nil {
				if w.status == 0 && p != http.ErrAbortHandler {
					fail(w, 500, "internal_error")
				} else {
					w.reason = "aborted"
				}
			}
			logger := slog.Info
			if p != nil || w.status >= 500 {
				logger = slog.Error
			}
			logger("request", "request_id", id, "method", r.Method, "route", r.Pattern, "status", w.status, "reason", w.reason, "duration_us", time.Since(start).Microseconds())
			// Abort the stream if the response was already committed.
			if p != nil && w.reason == "aborted" {
				panic(http.ErrAbortHandler)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
