# Desenvolvimento

## Estrutura

- `client.go` monta a fachada `waha.Client` e compartilha um adapter HTTP entre as features.
- `features/<recurso>/` organiza as operações por recurso. Os tipos ficam nos arquivos de contratos e os testes ficam junto da feature.
- `internal/httpclient` concentra autenticação, transporte e decodificação de respostas. `internal/httpmock` reúne os servidores HTTP usados pelos testes.
- `features/webhooks` fornece o handler de entrada da aplicação. Ele pode ser usado sem criar um cliente WAHA.
- `.docker/compose.yaml` define o ambiente WAHA local. `_local/` é ignorado pelo Git e pode guardar programas de verificação manual.

Para estender o SDK, use o [OpenAPI WAHA 2026.11.1](doc-waha.json) como referência para método, caminho, parâmetros e resposta. Preserve o JSON bruto quando o servidor omitir a estrutura de uma resposta variável. Ao atualizar o WAHA de referência, atualize o JSON, o digest no Compose e a versão no [guia local](waha-local.md).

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

`TestOpenAPIRoutes` executa a fachada pública com um transporte simulado e verifica todos os pares de método HTTP e rota não depreciados no OpenAPI, os parâmetros de consulta obrigatórios, a presença do corpo JSON obrigatório e a propagação de erros HTTP. Os testes por recurso verificam os contratos de requisição e resposta de casos específicos. Os testes de rotas e de webhooks podem ser executados sem subir o WAHA.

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
