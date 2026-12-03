// Package checker runs concurrent HTTP health checks against a list of targets.
package checker

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Target is a single endpoint to be checked.
type Target struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	ExpectedStatus int    `json:"expected_status"`
	TimeoutMS      int    `json:"timeout_ms"`
}

// Result holds the outcome of checking one target.
type Result struct {
	Target  Target
	Up      bool
	Status  int
	Latency time.Duration
	Err     error
}

// Check performs a single HTTP GET against the target.
func Check(ctx context.Context, client *http.Client, t Target) Result {
	expected := t.ExpectedStatus
	if expected == 0 {
		expected = http.StatusOK
	}
	timeout := time.Duration(t.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	res := Result{Target: t}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL, nil)
	if err != nil {
		res.Err = err
		return res
	}

	start := time.Now()
	resp, err := client.Do(req)
	res.Latency = time.Since(start)
	if err != nil {
		res.Err = err
		return res
	}
	defer resp.Body.Close()

	res.Status = resp.StatusCode
	res.Up = resp.StatusCode == expected
	if !res.Up {
		res.Err = fmt.Errorf("expected status %d, got %d", expected, resp.StatusCode)
	}
	return res
}

// CheckAll checks every target concurrently, limiting parallelism to `workers`.
// Results are returned in the same order as the targets.
func CheckAll(ctx context.Context, client *http.Client, targets []Target, workers int) []Result {
	if workers <= 0 {
		workers = 1
	}
	results := make([]Result, len(targets))
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup

	for i, t := range targets {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, t Target) {
			defer wg.Done()
			defer func() { <-sem }()
			results[i] = Check(ctx, client, t)
		}(i, t)
	}
	wg.Wait()
	return results
}
