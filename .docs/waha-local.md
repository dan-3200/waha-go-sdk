# WAHA local com Docker

O Compose fixa o **WAHA Core 2026.11.1** pelo digest da imagem `linux/amd64` abaixo. A mesma versão identifica o [OpenAPI local](doc-waha.json).

```text
devlikeapro/waha@sha256:10269d02a020472ca6ed6d58a3a7c3a67cae6a551bb45ebdfe3492077121feaf
```

Consulte `client.Server.Version` para confirmar a versão, a edição e o motor da instância. A disponibilidade de uma operação depende da edição e do motor configurados no WAHA.

## Subir os serviços

Na raiz do repositório, copie o modelo de configuração caso ainda não exista um `.env`:

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
```

Preencha `WAHA_API_KEY` e `WAHA_DASHBOARD_PASSWORD` no `.env` com valores próprios. A chave autentica as chamadas à API. A senha autentica o login do usuário `admin` no painel.

```powershell
docker compose --env-file .env -f .docker/compose.yaml up -d
docker compose --env-file .env -f .docker/compose.yaml ps
```

A API fica em `http://127.0.0.1:3000`. Abra `http://127.0.0.1:3000/dashboard/` para acessar o painel. Se o painel pedir a conexão de um worker, informe o endereço da API e a chave `WAHA_API_KEY`.

O Compose usa o projeto `evo-go` e guarda sessões e mídia nos volumes `evo-go_waha_sessions` e `evo-go_waha_media`.

## Parear e testar

1. Crie e inicie uma sessão pelo painel. Pelo SDK, use `Sessions.Create` ou `Sessions.Start` para uma sessão existente.
2. Quando o WAHA solicitar pareamento, escaneie o QR com o WhatsApp. Pelo SDK, `Auth.QRImage` retorna os bytes PNG, `Auth.QRBase64` retorna a imagem em Base64 e `Auth.QRRaw` retorna o conteúdo textual codificado no QR.
3. Espere a sessão chegar a `WORKING`. O exemplo do README lista todas as sessões e seus status.
4. Para enviar uma mensagem, chame `Contacts.CheckExists` com o número internacional e use o `ChatID` confirmado em `Messages.SendText`. Confira o status da sessão antes do envio.

O SDK lê a chave fornecida em `ClientOptions.APIKey`. Se o seu programa usa `os.Getenv("WAHA_API_KEY")`, exporte a variável no processo do aplicativo. O arquivo usado pelo Compose não é carregado automaticamente pelo SDK.

Para ver o log do serviço ou interrompê-lo preservando os volumes:

```powershell
docker compose --env-file .env -f .docker/compose.yaml logs -f waha
docker compose --env-file .env -f .docker/compose.yaml stop waha
```

## Referências

- [Painel WAHA](https://waha.devlike.pro/docs/how-to/dashboard/)
- [Sessões e pareamento no WAHA](https://waha.devlike.pro/docs/how-to/sessions/)
