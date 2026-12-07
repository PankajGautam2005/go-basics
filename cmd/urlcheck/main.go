package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type result struct {
	url    string
	status int
	err    error
}

func main() {
	file := flag.String("file", "urls.txt", "path to a file with one URL per line")
	workers := flag.Int("workers", 5, "number of concurrent workers")
	timeout := flag.Duration("timeout", 5*time.Second, "timeout per request (e.g. 2s, 500ms)")
	flag.Parse()

	if *workers < 1 {
		fmt.Fprintln(os.Stderr, "error: -workers must be at least 1")
		os.Exit(1)
	}

	urls, err := readURLs(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	results := checkAll(urls, *workers, *timeout)

	sort.Slice(results, func(i, j int) bool { return results[i].url < results[j].url })

	failed := 0
	for _, r := range results {
		switch {
		case errors.Is(r.err, context.DeadlineExceeded):
			fmt.Printf("%-40s TIMEOUT\n", r.url)
			failed++
		case r.err != nil:
			fmt.Printf("%-40s ERROR: %v\n", r.url, r.err)
			failed++
		default:
			fmt.Printf("%-40s %d\n", r.url, r.status)
		}
	}
	fmt.Printf("\nChecked %d URLs, %d failed\n", len(results), failed)
}

func readURLs(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var urls []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if line := scanner.Text(); line != "" {
			urls = append(urls, line)
		}
	}
	return urls, scanner.Err()
}

func checkAll(urls []string, workers int, timeout time.Duration) []result {
	jobs := make(chan string)
	results := make(chan result)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				results <- check(u, timeout)
			}
		}()
	}

	go func() {
		for _, u := range urls {
			jobs <- u
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var all []result
	for r := range results {
		all = append(all, r)
	}
	return all
}

func check(url string, timeout time.Duration) result {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return result{url: url, err: err}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return result{url: url, err: err}
	}
	defer resp.Body.Close()

	return result{url: url, status: resp.StatusCode}
}
