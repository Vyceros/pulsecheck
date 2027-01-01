package checker

import (
	"net/http"
	"time"
)

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

func Check(client *http.Client, url string) Result {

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
