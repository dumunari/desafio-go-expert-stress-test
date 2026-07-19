package main

import (
	"flag"
	"fmt"
	"os"

	"desafio-go-expert-stress-test/internal/loadtest"
	"desafio-go-expert-stress-test/internal/report"

	_ "golang.org/x/crypto/x509roots/fallback"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Stress Test CLI - Ferramenta em Go para testes de carga em serviços HTTP\n\n")
		fmt.Fprintf(os.Stderr, "Uso:\n")
		fmt.Fprintf(os.Stderr, "  stress-test --url=<url> --requests=<total> [--concurrency=<concorrencia>]\n\n")
		fmt.Fprintf(os.Stderr, "Opções:\n")
		flag.PrintDefaults()
	}

	url := flag.String("url", "", "URL do serviço a ser testado (obrigatório)")
	requests := flag.Int("requests", 0, "Número total de requisições a serem realizadas (obrigatório)")
	concurrency := flag.Int("concurrency", 1, "Número de chamadas simultâneas")
	help := flag.Bool("help", false, "Exibe esta mensagem de ajuda")
	flag.BoolVar(help, "h", false, "Exibe esta mensagem de ajuda (atalho)")
	flag.Parse()

	if *help {
		flag.Usage()
		os.Exit(0)
	}

	if *url == "" {
		fmt.Fprintln(os.Stderr, "erro: --url é obrigatório")
		fmt.Fprintln(os.Stderr, "\nExecute com --help para ver as opções disponíveis.")
		os.Exit(1)
	}
	if *requests <= 0 {
		fmt.Fprintln(os.Stderr, "erro: --requests deve ser maior que zero")
		fmt.Fprintln(os.Stderr, "\nExecute com --help para ver as opções disponíveis.")
		os.Exit(1)
	}
	if *concurrency <= 0 {
		fmt.Fprintln(os.Stderr, "erro: --concurrency deve ser maior que zero")
		fmt.Fprintln(os.Stderr, "\nExecute com --help para ver as opções disponíveis.")
		os.Exit(1)
	}

	result := loadtest.Run(*url, *requests, *concurrency)
	report.Print(os.Stdout, result)
}
