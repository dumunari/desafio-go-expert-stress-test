package report

import (
	"bytes"
	"net/http"
	"strings"
	"testing"
	"time"

	"desafio-go-expert-stress-test/internal/loadtest"
)

func TestPrint(t *testing.T) {
	result := loadtest.Result{
		TotalRequests: 100,
		TotalTime:     2 * time.Second,
		StatusCodes: map[int]int{
			http.StatusOK:                  80,
			http.StatusNotFound:            15,
			http.StatusInternalServerError: 5,
		},
		Errors: 8,
	}

	var buf bytes.Buffer
	Print(&buf, result)
	out := buf.String()

	for _, want := range []string{
		"Tempo total gasto:         2s",
		"Total de requisições:      100",
		"Requisições com status 200: 80 (80.00% do total)",
		"Erros de conexão:          8 (8.00% do total)",
		"Total de erros (conexão + HTTP): 28 (28.00% do total)",
		" - Erros 5xx: 5 (25.00% do total de erros HTTP)",
		" - Erros 4xx: 15 (75.00% do total de erros HTTP)",
		"Distribuição de outros status HTTP:",
		"  404: 15 (15.00% do total)",
		"  500: 5 (5.00% do total)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("relatório não contém %q, saída:\n%s", want, out)
		}
	}
}

func TestPrint_ZeroErrorsAndZeroTotal(t *testing.T) {
	result := loadtest.Result{
		TotalRequests: 0,
		TotalTime:     time.Second,
		StatusCodes:   map[int]int{},
		Errors:        0,
	}

	var buf bytes.Buffer
	Print(&buf, result)
	out := buf.String()

	for _, want := range []string{
		"Requisições com status 200: 0 (0.00% do total)",
		"Erros de conexão:          0 (0.00% do total)",
		"Total de erros (conexão + HTTP): 0 (0.00% do total)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("relatório não contém %q, saída:\n%s", want, out)
		}
	}

	if strings.Contains(out, "total de erros HTTP") {
		t.Errorf("não deveria exibir detalhamento de erros HTTP quando não há 4xx/5xx, saída:\n%s", out)
	}
}
