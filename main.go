package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("usage: go run . <url1> [url2 ...]")
		os.Exit(1)
	}
	client := &http.Client{Timeout: 10 * time.Second}

	for _, target := range os.Args[1:] {
		if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
			target = "https://" + target
		}

		result := check(client, target)

		printResult(result)

	}

}

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

func check(client *http.Client, url string) Result {

	start := time.Now()
	resp, err := client.Get(url)
	duration := time.Since(start)
	if err != nil {

		return Result{
			URL:      url,
			Duration: duration,
			Err:      err,
		}

	}

	defer resp.Body.Close()
	return Result{
		URL:        url,
		StatusCode: resp.StatusCode,
		Duration:   duration,
	}
}

func printResult(r Result) {

	target, err, code, duration := r.URL, r.Err, r.StatusCode, r.Duration.Round(time.Millisecond)

	if err != nil {
		fmt.Printf("[DOWN]: %s -> [Error]: %v\n", target, err)
	}

	if code >= 400 {
		fmt.Printf("[DOWN]: %s -> [Code]: %v\n", target, code)
	}

	if code >= 200 && code <= 399 {
		fmt.Printf("[UP]: %v\n[Code]: %v\n[Duration]:%v\n", target, code, duration)
	}

}
