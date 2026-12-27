package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"sync"
	"time"
)

const clients = 40
const ms = time.Millisecond

// Simulate a pool with four slots. Waiting and active work both honor cancellation.
func backend(delay, limit time.Duration, reject bool) http.HandlerFunc {
	pool := make(chan struct{}, 4)
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if limit > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, limit)
			defer cancel()
		}
		if reject {
			select {
			case pool <- struct{}{}:
			default:
				w.WriteHeader(503)
				return
			}
		} else {
			select {
			case pool <- struct{}{}:
			case <-ctx.Done():
				w.WriteHeader(504)
				return
			}
		}
		defer func() { <-pool }()
		select {
		case <-time.After(delay):
			w.WriteHeader(200)
		case <-ctx.Done():
			w.WriteHeader(504)
		}
	}
}

func measure(name string, delay, limit time.Duration, reject bool) {
	before := runtime.NumGoroutine()
	srv := httptest.NewServer(backend(delay, limit, reject))
	client := srv.Client()
	client.Timeout = 5 * time.Second
	start := make(chan struct{})
	var wg sync.WaitGroup
	var codes [clients]int
	var elapsed [clients]time.Duration
	for i := range clients {
		wg.Go(func() {
			<-start
			t := time.Now()
			res, err := client.Get(srv.URL)
			if err == nil {
				codes[i] = res.StatusCode
				res.Body.Close()
			}
			elapsed[i] = time.Since(t)
		})
	}
	close(start)
	time.Sleep(30 * ms)
	during := runtime.NumGoroutine()
	wg.Wait()
	client.CloseIdleConnections()
	srv.Close()
	time.Sleep(50 * ms)
	after := runtime.NumGoroutine()
	counts := map[int]int{}
	var ok []time.Duration
	withinTarget := 0
	for i, c := range codes {
		counts[c]++
		if c == 200 {
			ok = append(ok, elapsed[i])
			if elapsed[i] <= 300*ms {
				withinTarget++
			}
		}
	}
	fmt.Printf("%s status=%v ok_300ms=%d p95_all=%v p95_ok=%v goroutines=%d/%d/%d\n", name, counts, withinTarget, p95(elapsed[:]), p95(ok), before, during, after)
}
func p95(d []time.Duration) string {
	if len(d) == 0 {
		return "n/a"
	}
	slices.Sort(d)
	return d[(95*len(d)+99)/100-1].Round(ms).String()
}
func main() {
	measure("normal", 5*ms, 0, false)
	measure("slow", 100*ms, 0, false)
	measure("faster", 20*ms, 0, false)
	measure("timeout", 100*ms, 250*ms, false)
	measure("reject", 100*ms, 0, true)
}
