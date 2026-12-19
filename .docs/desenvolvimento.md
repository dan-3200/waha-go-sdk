# Desenvolvimento

## Estrutura

- `client.go` monta a fachada `waha.Client` e compartilha um adapter HTTP entre as features.
- `features/<recurso>/api.go` contém as operações. Os tipos ficam em `contracts.go` e os testes ficam no diretório da própria feature.
- `internal/httpclient` concentra autenticação, transporte e decodificação de respostas. `internal/httpmock` reúne os servidores HTTP usados pelos testes.
- `features/webhooks` fornece o handler de entrada da aplicação. Ele pode ser usado sem criar um cliente WAHA.
- `.docker/compose.yaml` define o ambiente WAHA local. `_local/` é ignorado pelo Git e pode guardar programas de verificação manual.

Para estender o SDK, use o OpenAPI do WAHA como referência para o método, caminho, parâmetros e contrato de resposta. Quando o servidor omitir a estrutura de uma resposta variável, preserve o JSON bruto em vez de supor um formato.

## Erros

As operações aceitam `context.Context` para timeout e cancelamento. Por padrão, o transporte usa um cliente HTTP com timeout de 30 segundos. Para configurar o transporte no aplicativo, passe um `*http.Client` em `waha.ClientOptions.HTTPClient`.

Use `errors.As` com `*waha.HTTPError` para distinguir respostas HTTP fora de `2xx`:

```go
var httpErr *waha.HTTPError
if errors.As(err, &httpErr) {
	log.Printf("WAHA retornou HTTP %d em %s", httpErr.StatusCode, httpErr.Path)
}
```

## Verificações

Na raiz do repositório:

```sh
go test -mod=readonly ./...
go vet -mod=readonly ./...
```

Os testes de rotas e de webhooks usam requisições HTTP de teste e podem ser executados sem subir o WAHA.

### Lint

Baixe o binário do golangci-lint v2.16.0 para seu sistema e arquitetura. No Windows x64, use `golangci-lint-2.16.0-windows-amd64.zip`. Extraia o arquivo fora do repositório e adicione ao `PATH` a pasta que contém o executável. [Binários oficiais da v2.16.0](https://github.com/golangci/golangci-lint/releases/tag/v2.16.0)

Confirme que `version` mostra `2.16.0` e rode o lint na raiz do repositório:

```sh
golangci-lint version
golangci-lint run
```

O binário lê a configuração [`.golangci.yml`](../.golangci.yml). Os arquivos `go.mod` e `go.sum` da raiz são da biblioteca.

## Referências

- [OpenAPI do WAHA](https://waha.devlike.pro/docs/how-to/swagger/)
- [Instalação do golangci-lint](https://golangci-lint.run/docs/welcome/install/)
