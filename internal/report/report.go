package report

import (
	"fmt"
	"io"
	"net/http"
	"sort"

	"desafio-go-expert-stress-test/internal/loadtest"
)

// Print exibe o relatório final do teste de carga no writer informado.
func Print(w io.Writer, result loadtest.Result) {
	fmt.Fprintln(w, "Relatório de Teste de Carga")
	fmt.Fprintln(w, "===========================")

	total := result.TotalRequests
	ok := result.StatusCodes[http.StatusOK]
	connErrors := result.Errors

	errors4xx := sumStatusRange(result.StatusCodes, 400, 499)
	errors5xx := sumStatusRange(result.StatusCodes, 500, 599)
	totalHTTPErrors := errors4xx + errors5xx
	totalErrors := connErrors + totalHTTPErrors

	fmt.Fprintf(w, "Tempo total gasto:         %s\n", result.TotalTime)
	fmt.Fprintf(w, "Total de requisições:      %d\n", result.TotalRequests)
	fmt.Fprintf(w, "Requisições com status 200: %d (%.2f%% do total)\n", ok, pct(ok, total))
	fmt.Fprintf(w, "Erros de conexão:          %d (%.2f%% do total)\n", connErrors, pct(connErrors, total))
	fmt.Fprintf(w, "Total de erros (conexão + HTTP): %d (%.2f%% do total)\n", totalErrors, pct(totalErrors, total))
	if totalHTTPErrors > 0 {
		fmt.Fprintf(w, " - Erros 5xx: %d (%.2f%% do total de erros HTTP)\n", errors5xx, pct(errors5xx, totalHTTPErrors))
		fmt.Fprintf(w, " - Erros 4xx: %d (%.2f%% do total de erros HTTP)\n", errors4xx, pct(errors4xx, totalHTTPErrors))
	}

	codes := make([]int, 0, len(result.StatusCodes))
	for code := range result.StatusCodes {
		if code != http.StatusOK {
			codes = append(codes, code)
		}
	}
	sort.Ints(codes)

	if len(codes) > 0 {
		fmt.Fprintln(w, "Distribuição de outros status HTTP:")
		for _, code := range codes {
			count := result.StatusCodes[code]
			fmt.Fprintf(w, "  %d: %d (%.2f%% do total)\n", code, count, pct(count, total))
		}
	}
}

func sumStatusRange(statusCodes map[int]int, min, max int) int {
	sum := 0
	for code, count := range statusCodes {
		if code >= min && code <= max {
			sum += count
		}
	}
	return sum
}

func pct(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) * 100 / float64(total)
}
