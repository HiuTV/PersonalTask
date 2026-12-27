package main

import (
	"github.com/HiuTV/PersonalTask/backend/internal/httpapi"
	"github.com/HiuTV/PersonalTask/backend/internal/memory"
	"github.com/HiuTV/PersonalTask/backend/internal/task"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	server := http.Server{Addr: "127.0.0.1:8080", Handler: httpapi.New(task.Service{Store: memory.New()}), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}
