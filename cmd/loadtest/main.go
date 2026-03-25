package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type result struct {
	duration time.Duration
	status   int
	err      error
}

func main() {
	var (
		baseURL     = flag.String("base-url", "http://localhost:8080", "service base URL")
		roomID      = flag.String("room-id", "22b91e7b-f540-4b22-843f-ed1286a2d53f", "room UUID")
		date        = flag.String("date", time.Now().UTC().Format("2006-01-02"), "slot date in YYYY-MM-DD")
		token       = flag.String("token", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMDAwMDAwMDAtMDAwMC0wMDAwLTAwMDAtMDAwMDAwMDAwMDAxIiwicm9sZSI6ImFkbWluIiwiZXhwIjoxNzc0NTI2MjI0LCJpYXQiOjE3NzQ0Mzk4MjR9.kjDjkatLo729k2iYHfiQBH5MH_oxS1fKKZvvcbbE848", "bearer token")
		requests    = flag.Int("requests", 200, "total request count")
		concurrency = flag.Int("concurrency", 20, "number of parallel workers")
		timeout     = flag.Duration("timeout", 3*time.Second, "request timeout")
	)
	flag.Parse()

	if *roomID == "" || *token == "" {
		fmt.Fprintln(os.Stderr, "room-id and token are required")
		os.Exit(1)
	}

	targetURL := fmt.Sprintf("%s/rooms/%s/slots/list?date=%s", trimTrailingSlash(*baseURL), *roomID, *date)
	client := &http.Client{Timeout: *timeout}

	jobs := make(chan struct{})
	results := make(chan result, *requests)

	var wg sync.WaitGroup
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for range jobs {
				startedAt := time.Now()
				req, err := http.NewRequest(http.MethodGet, targetURL, nil)
				if err != nil {
					results <- result{err: err}
					continue
				}

				req.Header.Set("Authorization", "Bearer "+*token)

				resp, err := client.Do(req)
				if err != nil {
					results <- result{duration: time.Since(startedAt), err: err}
					continue
				}

				_ = resp.Body.Close()
				results <- result{duration: time.Since(startedAt), status: resp.StatusCode}
			}
		}()
	}

	go func() {
		for i := 0; i < *requests; i++ {
			jobs <- struct{}{}
		}

		close(jobs)
		wg.Wait()
		close(results)
	}()

	durations := make([]time.Duration, 0, *requests)
	var (
		successes int64
		failures  int64
	)

	for item := range results {
		if item.err != nil || item.status >= http.StatusBadRequest {
			atomic.AddInt64(&failures, 1)
			continue
		}

		durations = append(durations, item.duration)
		atomic.AddInt64(&successes, 1)
	}

	if len(durations) == 0 {
		fmt.Println("no successful requests")
		os.Exit(1)
	}

	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})

	totalDuration := time.Duration(0)
	for _, duration := range durations {
		totalDuration += duration
	}

	fmt.Printf("target: %s\n", targetURL)
	fmt.Printf("requests: %d\n", *requests)
	fmt.Printf("concurrency: %d\n", *concurrency)
	fmt.Printf("successes: %d\n", successes)
	fmt.Printf("failures: %d\n", failures)
	fmt.Printf("avg: %s\n", totalDuration/time.Duration(len(durations)))
	fmt.Printf("p50: %s\n", percentile(durations, 0.50))
	fmt.Printf("p95: %s\n", percentile(durations, 0.95))
	fmt.Printf("p99: %s\n", percentile(durations, 0.99))
}

func percentile(values []time.Duration, ratio float64) time.Duration {
	if len(values) == 0 {
		return 0
	}

	index := int(float64(len(values)-1) * ratio)

	return values[index]
}

func trimTrailingSlash(value string) string {
	for len(value) > 0 && value[len(value)-1] == '/' {
		value = value[:len(value)-1]
	}

	return value
}
