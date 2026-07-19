# Stress Test CLI

CLI em Go para realizar testes de carga em serviços web, disparando um número exato de requisições HTTP distribuídas entre chamadas simultâneas, com relatório detalhado ao final.

## Parâmetros

| Flag            | Obrigatório | Descrição                                  |
|-----------------|-------------|---------------------------------------------|
| `--url`         | sim         | URL do serviço a ser testado                 |
| `--requests`    | sim         | Número total de requisições a serem realizadas |
| `--concurrency` | não (padrão `1`) | Número de chamadas simultâneas          |
| `--help` / `-h` | não         | Exibe a mensagem de ajuda e encerra          |

O total de requisições definido em `--requests` é sempre cumprido de forma exata, independentemente do valor de `--concurrency` — as requisições são distribuídas entre os workers concorrentes até se esgotarem.

## Usando a imagem do Docker Hub

Sem precisar clonar o repositório ou fazer build:

```bash
docker run emunari/desafio-go-expert-stress-test --url=http://google.com --requests=1000 --concurrency=10
```

```bash
docker run emunari/desafio-go-expert-stress-test --help
```

## Build da imagem Docker

Na raiz do projeto:

```bash
docker build -t stress-test .
```

## Executando o teste (imagem local)

```bash
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

### Exemplo de saída

```
Relatório de Teste de Carga
===========================
Tempo total gasto:         2.531s
Total de requisições:      1000
Requisições com status 200: 950 (95.00% do total)
Erros de conexão:          20 (2.00% do total)
Total de erros (conexão + HTTP): 50 (5.00% do total)
 - Erros 5xx: 20 (66.67% do total de erros HTTP)
 - Erros 4xx: 10 (33.33% do total de erros HTTP)
Distribuição de outros status HTTP:
  404: 10 (1.00% do total)
  500: 20 (2.00% do total)
```

As linhas `- Erros 5xx` e `- Erros 4xx` só aparecem quando há ao menos um erro HTTP (4xx ou 5xx). A seção `Distribuição de outros status HTTP` só aparece quando há códigos diferentes de 200.

### Ajuda

```bash
docker run stress-test --help
```

## Rodando localmente (sem Docker)

Requer Go 1.25+.

```bash
go run ./cmd/stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Testes automatizados

```bash
go test ./...
```

## Estrutura do projeto

```
cmd/stress-test/     # ponto de entrada da CLI (parsing de flags)
internal/loadtest/    # execução concorrente das requisições HTTP
internal/report/      # geração do relatório final
```
