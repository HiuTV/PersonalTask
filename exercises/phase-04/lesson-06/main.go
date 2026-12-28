package main

import (
	"context"
	"fmt"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const requests = 100

type result struct {
	wait, sql, total time.Duration
	expired          bool
	err              error
}

func main() {
	fmt.Println("workload pool ok timeout wait_p95_ms sql_p95_ms total_p95_ms batch_ms")
	for _, size := range []int32{2, 5, 10, 20, 40} {
		run(size)
	}
}

func run(size int32) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig("host=/var/run/postgresql dbname=personal_task_lab application_name=pool_lab")
	if err != nil {
		log.Fatal(err)
	}
	cfg.MaxConns = size
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	// Hold every connection once so dialing is outside the measurements.
	var warm []*pgxpool.Conn
	for range size {
		c, err := pool.Acquire(ctx)
		if err != nil {
			log.Fatal(err)
		}
		warm = append(warm, c)
	}
	for _, c := range warm {
		c.Release()
	}
	for _, test := range []struct {
		name, sql string
		budget    time.Duration
		want      int64
	}{
		{"sleep", "SELECT 1 FROM pg_sleep(0.020)", 5 * time.Second, 1},
		{"bounded", "SELECT 1 FROM pg_sleep(0.020)", 75 * time.Millisecond, 1},
		{"sum", "SELECT sum(i) FROM generate_series(1,100000) i", 5 * time.Second, 5000050000},
	} {
		start := make(chan struct{})
		var ready sync.WaitGroup
		ready.Add(requests)
		out := make(chan result, requests)
		for range requests {
			go func() {
				ready.Done()
				<-start
				t := time.Now()
				acq, stop := context.WithTimeout(ctx, test.budget)
				c, err := pool.Acquire(acq)
				stop()
				if err != nil {
					out <- result{expired: err == context.DeadlineExceeded, err: err}
					return
				}
				q := time.Now()
				var value int64
				err = c.QueryRow(ctx, test.sql).Scan(&value)
				end := time.Now()
				c.Release()
				if err == nil && value != test.want {
					err = fmt.Errorf("unexpected result %d", value)
				}
				out <- result{wait: q.Sub(t), sql: end.Sub(q), total: end.Sub(t), err: err}
			}()
		}
		ready.Wait()
		begin := time.Now()
		close(start)
		var wait, sql, total []time.Duration
		for range requests {
			r := <-out
			if r.expired && test.name == "bounded" {
				continue
			}
			if r.err != nil {
				log.Fatal(r.err)
			}
			wait = append(wait, r.wait)
			sql = append(sql, r.sql)
			total = append(total, r.total)
		}
		elapsed := time.Since(begin)
		fmt.Printf("%s %d %d %d %.2f %.2f %.2f %.2f\n", test.name, size, len(total), requests-len(total), p95(wait), p95(sql), p95(total), elapsed.Seconds()*1000)
	}
}

func p95(values []time.Duration) float64 {
	if len(values) == 0 {
		return -1
	}
	slices.Sort(values)
	return values[(95*len(values)-1)/100].Seconds() * 1000
}
