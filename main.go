package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Result struct {
	URL		string
	StatusCode	int
	ResponseTime	time.Duration
	Error		error
}

// checkURL performs a GET request and sends the result to a channel
func checkURL(url string, wg *sync.WaitGroup, results chan<- Result) {
	// Signal to WaitGroup that this goroutine is done when the function completes
	defer wg.Done()

	start := time.Now()

	// Configure a client with a strict 5-second timeout
	client := http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get(url)
	duration := time.Since(start)

	if err != nil {
		results <- Result{
			URL:          url,
			ResponseTime: duration,
			Error:        err,
		}
		return
	}
	defer resp.Body.Close()

	results <- Result{
		URL:          url,
		StatusCode:   resp.StatusCode,
		ResponseTime: duration,
		Error:        nil,
	}
}

func main() {
	urls := []string{
		"https://golang.org",
		"https://google.com",
		"https://github.com",
		"https://httpbin.org/delay/1",
		"https://this-domain-does-not-exist-12345.com",
		"https://api.github.com",
	}

	var wg sync.WaitGroup
	// Buffered channel so goroutines don't block on send
	results := make(chan Result, len(urls))

	fmt.Printf("Starting health check for %d URLs...\n\n", len(urls))
	startTime := time.Now()

	// 1. Spawn a goroutine for each URL
	for _, url := range urls {
		wg.Add(1)
		go checkURL(url, &wg, results) // Start a goroutine for each URL
	}

	// 2. Monitor completion in a separate goroutine and close channel
	go func() {
		wg.Wait()
		close(results)
	}()

	// 3. Collect and print results as they arrive
	var success, failed int
	for res := range results {
		if res.Error != nil {
			failed++
			fmt.Printf("[FAIL] %-45s | Latency: %7v | Error: %v\n", res.URL, res.ResponseTime.Round(time.Millisecond), res.Error)
		} else {
			success++
			fmt.Printf("[OK %d] %-43s | Latency: %7v\n", res.StatusCode, res.URL, res.ResponseTime.Round(time.Millisecond))
		}
	}

	totalTime := time.Since(startTime)
	fmt.Printf("\n--- Summary ---\n")
	fmt.Printf("Passed: %d | Failed: %d | Total Time: %v\n", success, failed, totalTime.Round(time.Millisecond))
}