package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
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
	anyDown := false

	for _, c := range cfg.Checks {

		result := checker.Check(client, c.URL)

		printResult(c.Name, result)

		if result.Err != nil || result.StatusCode >= 400 {
			anyDown = true
		}
	}

	if anyDown {
		os.Exit(1)
	}

}

func printResult(name string, r checker.Result) {

	target, err, code, duration := r.URL, r.Err, r.StatusCode, r.Duration.Round(time.Millisecond)

	if err != nil {
		fmt.Printf("[DOWN]: %s (%s) -> [Error]: %v\n", name, target, err)
	}

	if code >= 400 {
		fmt.Printf("[DOWN]: %s (%s) -> [Code]: %v\n", name, target, code)
	}

	if code >= 200 && code <= 399 {
		fmt.Printf("[UP]: %v [Code]: %v [Duration]:%v\n", target, code, duration)
	}

}
