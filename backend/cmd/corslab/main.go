// Command corslab isolates browser experiments from the development database.
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/HiuTV/PersonalTask/backend/internal/httpapi"
	"github.com/HiuTV/PersonalTask/backend/internal/memory"
	"github.com/HiuTV/PersonalTask/backend/internal/task"
)

const uiOrigin = "http://127.0.0.1:8055"

func allowLab(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		if r.Header.Get("Origin") == uiOrigin {
			w.Header().Set("Access-Control-Allow-Origin", uiOrigin)
			w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
			if r.Method == http.MethodOptions {
				log.Printf("preflight %s %s headers=%s -> 204", r.Header.Get("Access-Control-Request-Method"), r.URL.Path, r.Header.Get("Access-Control-Request-Headers"))
				w.Header().Set("Access-Control-Allow-Methods", "GET, PATCH")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.Header().Set("Access-Control-Max-Age", "0")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	service := task.Service{Store: memory.New()}
	_, err := service.Write(context.Background(), 0, func(t *task.Task) error {
		t.Title = "Kiểm tra WAN"
		return nil
	}, false)
	if err != nil {
		log.Fatal(err)
	}
	api := httpapi.New(service)
	mux := http.NewServeMux()
	mux.Handle("/plain/", http.StripPrefix("/plain", api))
	mux.Handle("/cors/", http.StripPrefix("/cors", allowLab(api)))
	server := http.Server{Addr: "127.0.0.1:8085", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Lab API on %s, allowed origin %s", server.Addr, uiOrigin)
	log.Fatal(server.ListenAndServe())
}
