package main

import "testing"

func TestLookup(t *testing.T) {
	tasks := []Task{{42, "A"}, {7, "B"}, {99, "C"}}
	for _, build := range []func([]Task) Lookup{scan, indexed} {
		find := build(tasks)
		for _, want := range tasks {
			if got, ok := find(want.ID); !ok || got != want {
				t.Fatalf("want %v got %v, %v", want, got, ok)
			}
		}
		if _, ok := find(8); ok {
			t.Fatal("unexpected match")
		}
		if _, ok := build(nil)(42); ok {
			t.Fatal("match in empty list")
		}
	}
}
func BenchmarkLookup(b *testing.B) {
	for name, build := range map[string]func([]Task) Lookup{"scan": scan, "index": indexed} {
		b.Run(name, func(b *testing.B) {
			find := build(data(10000))
			ids := workload(10000)
			i := 0
			for b.Loop() {
				find(ids[i])
				i = (i + 1) % len(ids)
			}
		})
	}
}
