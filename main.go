// uptime-checker checks a list of HTTP endpoints and reports which are up.
// It exits with code 1 if any endpoint is down, so it can be used in CI or cron.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"text/tabwriter"
	"time"

	"github.com/LuccaTr/uptime-checker-go/checker"
)

func main() {
	configPath := flag.String("config", "config.json", "path to the JSON file with the targets")
	workers := flag.Int("workers", 5, "number of concurrent checks")
	interval := flag.Duration("interval", 0, "repeat the checks every interval (e.g. 30s); 0 runs once")
	flag.Parse()

	targets, err := loadTargets(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}

	client := &http.Client{}
	for {
		results := checker.CheckAll(context.Background(), client, targets, *workers)
		down := printResults(results)
		if *interval == 0 {
			if down > 0 {
				os.Exit(1)
			}
			return
		}
		time.Sleep(*interval)
	}
}

func loadTargets(path string) ([]checker.Target, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var targets []checker.Target
	if err := json.Unmarshal(data, &targets); err != nil {
		return nil, fmt.Errorf("invalid config %s: %w", path, err)
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("no targets in %s", path)
	}
	return targets, nil
}

func printResults(results []checker.Result) (down int) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "[%s]\n", time.Now().Format(time.RFC3339))
	fmt.Fprintln(w, "NAME\tSTATUS\tCODE\tLATENCY\tERROR")
	for _, r := range results {
		state := "UP"
		if !r.Up {
			state = "DOWN"
			down++
		}
		errMsg := "-"
		if r.Err != nil {
			errMsg = r.Err.Error()
		}
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\t%s\n",
			r.Target.Name, state, r.Status, r.Latency.Round(time.Millisecond), errMsg)
	}
	w.Flush()
	fmt.Printf("%d/%d up\n\n", len(results)-down, len(results))
	return down
}
