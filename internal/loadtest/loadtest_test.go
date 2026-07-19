package loadtest

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestRun_ExactTotalRequests(t *testing.T) {
	var hits int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&hits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	result := Run(server.URL, 50, 5)

	if result.TotalRequests != 50 {
		t.Errorf("TotalRequests = %d, esperado 50", result.TotalRequests)
	}
	if got := atomic.LoadInt64(&hits); got != 50 {
		t.Errorf("servidor recebeu %d requisições, esperado 50", got)
	}
	if result.StatusCodes[http.StatusOK] != 50 {
		t.Errorf("status 200 = %d, esperado 50", result.StatusCodes[http.StatusOK])
	}
	if result.Errors != 0 {
		t.Errorf("Errors = %d, esperado 0", result.Errors)
	}
}

func TestRun_StatusCodeDistribution(t *testing.T) {
	var count int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&count, 1)
		if n%2 == 0 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	result := Run(server.URL, 20, 4)

	if result.StatusCodes[http.StatusOK] != 10 {
		t.Errorf("status 200 = %d, esperado 10", result.StatusCodes[http.StatusOK])
	}
	if result.StatusCodes[http.StatusNotFound] != 10 {
		t.Errorf("status 404 = %d, esperado 10", result.StatusCodes[http.StatusNotFound])
	}
}

func TestRun_ConnectionError(t *testing.T) {
	result := Run("http://127.0.0.1:0", 3, 1)

	if result.Errors != 3 {
		t.Errorf("Errors = %d, esperado 3", result.Errors)
	}
	if result.TotalRequests != 3 {
		t.Errorf("TotalRequests = %d, esperado 3", result.TotalRequests)
	}
}
