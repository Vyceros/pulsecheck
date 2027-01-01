package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Vyceros/pulsecheck/internal/checker"
	"github.com/Vyceros/pulsecheck/internal/config"
)

func main() {

	cfg, err := config.Load("config.yaml")

	if err != nil {
		log.Fatalf("%v", err)
	}

	client := &http.Client{Timeout: cfg.Timeout}

	for _, c := range cfg.Checks {
		printResult(checker.Check(client, c.URL))
	}

	for _, target := range os.Args[1:] {
		if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
			target = "https://" + target
		}

		result := checker.Check(client, target)

		printResult(result)

	}

}

func printResult(r checker.Result) {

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
