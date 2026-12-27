package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"slices"
	"syscall"
	"time"
)

type Task struct {
	ID    int
	Title string
}
type Lookup func(int) (Task, bool)

func data(n int) []Task {
	tasks := make([]Task, n)
	for i := range tasks {
		tasks[i] = Task{ID: i + 1, Title: "Demo"}
	}
	return tasks
}
func scan(tasks []Task) Lookup {
	return func(id int) (Task, bool) {
		for _, t := range tasks {
			if t.ID == id {
				return t, true
			}
		}
		return Task{}, false
	}
}
func indexed(tasks []Task) Lookup {
	positions := make(map[int]int, len(tasks))
	for i, t := range tasks {
		positions[t.ID] = i
	}
	return func(id int) (Task, bool) {
		i, ok := positions[id]
		if !ok {
			return Task{}, false
		}
		return tasks[i], true
	}
}
func workload(n int) []int {
	rng := rand.New(rand.NewSource(42))
	ids := make([]int, 100000)
	for i := range ids {
		if i%10 != 0 {
			ids[i] = 1 + rng.Intn(n)
		} else {
			ids[i] = n + 1
		}
	}
	return ids
}
func cpuTime() time.Duration {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func heap() int64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc)
}
func measure(name string, n int, build func([]Task) Lookup) {
	tasks, ids := data(n), workload(n)
	before := heap()
	start := time.Now()
	find := build(tasks)
	setup := time.Since(start)
	extra := heap() - before
	// Collect batch latencies to reduce clock overhead on short lookups.
	const batch = 1000
	samples := make([]time.Duration, len(ids)/batch)
	errors := 0
	cpu := cpuTime()
	start = time.Now()
	for i := range samples {
		t := time.Now()
		for _, id := range ids[i*batch : (i+1)*batch] {
			task, ok := find(id)
			if ok != (id <= n) || (ok && task.ID != id) {
				errors++
			}
		}
		samples[i] = time.Since(t)
	}
	elapsed := time.Since(start)
	used := cpuTime() - cpu
	runtime.KeepAlive(tasks)
	runtime.KeepAlive(find)
	slices.Sort(samples)
	fmt.Printf("n=%d %s setup=%v heap_delta=%dB cpu=%v ops/s=%.0f p95_batch=%v errors=%d\n", n, name, setup, extra, used, float64(len(ids))/elapsed.Seconds(), samples[94], errors)
}
func main() {
	for _, n := range []int{10, 10000} {
		measure("scan", n, scan)
		measure("index", n, indexed)
	}
}
