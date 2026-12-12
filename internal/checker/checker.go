package checker

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/kelly-leon/deadlinks/internal/scanner"
)

type DeadLink struct {
	Link   scanner.Link
	Reason string
}

func CheckLinks(links []scanner.Link, numWorkers int, timeoutSec int) []DeadLink {
	jobs := make(chan scanner.Link, len(links))
	results := make(chan DeadLink, len(links))

	var wg sync.WaitGroup

	client := &http.Client{
		Timeout: time.Duration(timeoutSec) * time.Second,
	}

	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for link := range jobs {
				req, err := http.NewRequest("GET", link.URL, nil)
				if err != nil {
					results <- DeadLink{Link: link, Reason: "Invalid URL"}
					continue
				}
				req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; deadlinks/1.0)")

				resp, err := client.Do(req)
				if err != nil {
					results <- DeadLink{Link: link, Reason: "Timeout or Connection Error"}
					continue
				}
				resp.Body.Close()

				if resp.StatusCode >= 400 {
					results <- DeadLink{Link: link, Reason: fmt.Sprintf("HTTP %d", resp.StatusCode)}
				}
			}
		}()
	}

	for _, link := range links {
		jobs <- link
	}
	close(jobs)
	wg.Wait()
	close(results)

	var dead []DeadLink
	for d := range results {
		dead = append(dead, d)
	}
	return dead
}
