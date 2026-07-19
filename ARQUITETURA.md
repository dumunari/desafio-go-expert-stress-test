# Arquitetura Técnica — Stress Test CLI

## Visão geral

O projeto é uma CLI simples, dividida em 3 camadas bem separadas: **entrada** (`cmd`), **execução do teste** (`internal/loadtest`) e **apresentação** (`internal/report`). Fluxo: `main.go` lê os parâmetros → chama `loadtest.Run` → passa o `Result` pro `report.Print`.

```
main.go  →  loadtest.Run(url, requests, concurrency)  →  report.Print(resultado)
(flags)        (dispara as requisições)                    (imprime relatório)
```

## `cmd/stress-test/main.go` — ponto de entrada

Responsável só por parsing/validação de flags e orquestrar a chamada. Usa o pacote `flag` da stdlib:

- `--url` (string, obrigatório)
- `--requests` (int, obrigatório, > 0)
- `--concurrency` (int, padrão 1, > 0)
- `--help` / `-h` (bool, padrão false) — exibe a mensagem de uso e encerra com `os.Exit(0)`

A mensagem de ajuda é customizada via `flag.Usage`: mostra cabeçalho descritivo, uso e lista todas as opções com `flag.PrintDefaults()`. O pacote `flag` já trata `-h` e `--help` internamente, mas registrar as flags explicitamente garante que aparecem no `PrintDefaults` e permite o `os.Exit(0)` (sem o bool, o `flag` padrão sai com `os.Exit(2)` ao encontrar `-h`).

Se faltar algo, imprime erro em `os.Stderr`, sugere `--help` e sai com `os.Exit(1)` — isso é importante porque em Docker o exit code != 0 sinaliza falha do container.

A linha `_ "golang.org/x/crypto/x509roots/fallback"` (import em branco) existe por causa do `Dockerfile`: a imagem final é `FROM scratch`, ou seja, não tem nenhum certificado de CA instalado no sistema. Sem isso, qualquer chamada HTTPS falharia com erro de certificado desconhecido. Esse import embute os certificados raiz diretamente no binário — mesmo padrão usado no `desafio-go-expert-otel-zipkin`.

## `internal/loadtest/loadtest.go` — o motor do teste de carga

Esse é o coração técnico. A função `Run(url, totalRequests, concurrency)` implementa o padrão **worker pool**:

1. **Fila de trabalho (`jobs`)**: cria um channel bufferizado com exatamente `totalRequests` "fichas" (`struct{}{}`) e fecha o channel. Isso é o que garante o requisito "número total de requisições deve ser cumprido exato" — não importa quantos workers existam, o channel só tem `totalRequests` itens, nem um a mais.

2. **Workers concorrentes**: sobe `concurrency` goroutines. Cada uma faz `for range jobs`, ou seja, fica consumindo do channel até ele esvaziar e fechar. Isso distribui o trabalho automaticamente — não é uma divisão fixa tipo "10 requests pra cada worker", é competição livre pelo channel, então workers mais rápidos naturalmente pegam mais trabalho (bom para quando a latência varia).

3. **Sincronização**:
   - `sync.WaitGroup` (`wg`) espera todas as goroutines terminarem antes de retornar o resultado.
   - `sync.Mutex` (`mu`) protege o `map[int]int` de status codes e o contador de erros, porque múltiplas goroutines escrevem nessas variáveis ao mesmo tempo (maps em Go não são thread-safe).

4. **`doRequest`**: faz o `GET`, e crucialmente **drena o body** (`io.Copy(io.Discard, resp.Body)`) antes de fechar. Isso não é só limpeza — é o que permite o `http.Client` reaproveitar a conexão TCP/keep-alive em vez de abrir uma nova a cada request, o que faz muita diferença em teste de carga com concorrência alta.

5. **Cronometragem**: `time.Since(start)` mede só o tempo de execução das requisições (não conta o tempo de montar o channel, que é desprezível de qualquer forma).

O `http.Client` tem timeout de 30s — se o serviço travar, a requisição falha em vez de travar o teste inteiro pra sempre.

## `internal/report/report.go` — apresentação

Recebe um `io.Writer` (não escreve direto no stdout) — isso é o que permite testar a saída em memória com um `bytes.Buffer` nos testes, sem precisar capturar stdout de verdade.

Imprime, na ordem:
1. **Tempo total** e **total de requisições**.
2. **Status 200** com percentual sobre o total (`pct(ok, total)`).
3. **Erros de conexão** com percentual sobre o total — cobre timeout/DNS/TCP recusado, sem status HTTP.
4. **Total de erros (conexão + HTTP)** com percentual — fecha a conta visualmente.
5. **Erros 5xx / Erros 4xx** com percentual sobre o total de erros HTTP (4xx+5xx) — bloco condicional, só exibido quando `totalHTTPErrors > 0`, evitando linhas zeradas que poluem o output.
6. **Distribuição de outros status HTTP** — coleta as chaves do map, **ordena** (`sort.Ints`) pra saída ser determinística (maps em Go iteram em ordem aleatória), e exibe cada código com seu percentual sobre o total. Só imprime a seção se houver código diferente de 200.

As funções auxiliares `pct(part, total int) float64` e `sumStatusRange(codes map[int]int, min, max int) int` são privadas ao pacote e cobrem os casos de `total == 0` retornando 0.0, evitando divisão por zero.

## Testes

- `loadtest_test.go`: usa `httptest.NewServer` (servidor HTTP real, só que em memória/localhost) pra validar 3 cenários: total exato de requisições batendo no servidor, distribuição correta de status codes (par/ímpar → 200/404), e contagem de erros quando a conexão falha (usa `http://127.0.0.1:0`, porta inválida, pra forçar erro).
- `report_test.go`: valida que a string de saída contém os valores e percentuais esperados. Cobre dois cenários: (a) mix de 200 + erros de conexão + 4xx + 5xx, verificando todos os percentuais e a linha de distribuição por código; (b) totais zerados, garantindo que o bloco de 5xx/4xx não aparece.

Nenhum dos dois precisa mockar HTTP client — usam o client real contra um servidor real, o que dá mais confiança que o mecanismo de concorrência funciona de verdade (inclusive rodam com `-race` sem acusar data race).

## `Dockerfile` — build multi-stage

- **Stage 1 (`build`)**: imagem `golang:1.25-alpine`, compila com `CGO_ENABLED=0` (binário estático, sem dependência de libc) gerando um binário linux puro.
- **Stage 2 (`scratch`)**: imagem vazia (nem shell, nem libc, nem nada) — só copia o binário compilado. Resultado: imagem final minúscula (poucos MB) e com superfície de ataque mínima.
- **`ENTRYPOINT ["./stress-test"]`**: `ENTRYPOINT` em vez de `CMD` de propósito. Se fosse `CMD`, `docker run <imagem> --url=...` tentaria executar `--url=...` como se fosse um comando (e falharia). Com `ENTRYPOINT`, tudo que vem depois do nome da imagem no `docker run` é passado como argumento pro binário — é isso que faz o formato exigido no desafio (`docker run <imagem> --url=... --requests=... --concurrency=...`) funcionar sem subcomando extra.
