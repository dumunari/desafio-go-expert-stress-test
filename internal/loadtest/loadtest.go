package loadtest

import (
	"io"
	"net/http"
	"sync"
	"time"
)

// Result contém os dados coletados durante a execução do teste de carga.
type Result struct {
	TotalRequests int
	TotalTime     time.Duration
	StatusCodes   map[int]int
	Errors        int
}

// Run dispara exatamente totalRequests requisições HTTP GET para url,
// distribuídas entre concurrency workers, e retorna o relatório da execução.
func Run(url string, totalRequests, concurrency int) Result {
	jobs := make(chan struct{}, totalRequests)
	for i := 0; i < totalRequests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	var (
		mu          sync.Mutex
		statusCodes = make(map[int]int)
		errCount    int
		wg          sync.WaitGroup
	)

	client := &http.Client{Timeout: 30 * time.Second}

	start := time.Now()
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				statusCode, err := doRequest(client, url)
				mu.Lock()
				if err != nil {
					errCount++
				} else {
					statusCodes[statusCode]++
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	return Result{
		TotalRequests: totalRequests,
		TotalTime:     time.Since(start),
		StatusCodes:   statusCodes,
		Errors:        errCount,
	}
}

func doRequest(client *http.Client, url string) (int, error) {
	resp, err := client.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	// drena o body para permitir o reaproveitamento da conexão TCP
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, nil
}
