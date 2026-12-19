# WAHA Go SDK

Cliente Go para a API HTTP do WAHA. Use o SDK para gerenciar sessões do WhatsApp, enviar mensagens e consultar chats, contatos, grupos e presença. O pacote de webhooks recebe eventos no seu servidor HTTP.

O SDK mapeia as **196 operações não depreciadas** do [OpenAPI WAHA 2026.11.1](.docs/doc-waha.json). O [ambiente Docker local](.docs/waha-local.md) fixa a imagem do **WAHA Core 2026.11.1**. A disponibilidade de cada operação depende da edição e do motor da instância.

## Instalação

Requer **Go 1.27 ou superior**. O SDK usa apenas a biblioteca padrão do Go.

```sh
go get github.com/dan-3200/waha-go-sdk
```

Para usar as mudanças de um checkout local, execute no módulo do seu aplicativo:

```sh
go mod edit -replace github.com/dan-3200/waha-go-sdk=../waha-go-sdk
go get github.com/dan-3200/waha-go-sdk
```

Ajuste `../waha-go-sdk` para o caminho do checkout.

## Primeira consulta

Com o WAHA rodando, defina `WAHA_API_KEY` no ambiente do aplicativo. Salve o exemplo como `main.go` no módulo do aplicativo e execute `go run .`. Ele lista as sessões cadastradas, incluindo as paradas.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dan-3200/waha-go-sdk"
	"github.com/dan-3200/waha-go-sdk/features/sessions"
)

func main() {
	client, err := waha.NewClient(waha.ClientOptions{
		BaseURL: "http://127.0.0.1:3000",
		APIKey:  os.Getenv("WAHA_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	all := true
	items, err := client.Sessions.List(ctx, sessions.ListOptions{All: &all})
	if err != nil {
		log.Fatal(err)
	}

	for _, item := range items {
		fmt.Println(item.Name, item.Status)
	}
}
```

## Recursos

| API | Operações disponíveis |
| --- | --- |
| `client.Sessions` | Criar, consultar e controlar sessões, configurar webhooks e diagnosticar proxy |
| `client.APIKeys` | Listar, criar, atualizar e revogar chaves, incluindo chaves de mídia e controle por sessão |
| `client.Apps` | Listar, criar, consultar e excluir apps, atualizar configurações e limpar dados armazenados |
| `client.Apps.PhoneNumbers`, `BrazilianPhoneNumbers`, `ArgentinePhoneNumbers` e `MexicanPhoneNumbers` | Consultar e limpar os caches de números |
| `client.Apps.MCP` | Enviar mensagens JSON-RPC ao endpoint MCP e receber JSON ou eventos SSE |
| `client.Auth` | Parear por QR, código ou passkey e capturar a tela da sessão |
| `client.Calls` | Rejeitar chamadas recebidas |
| `client.Messages` | Enviar texto, mídia, figurinhas, localização, contatos, links com prévia e listas interativas, criar e votar em enquetes, responder a botões, gerar IDs, encaminhar, reagir, favoritar, confirmar leitura e indicar digitação |
| `client.Chats` | Listar, arquivar e excluir chats, consultar visão geral e foto, controlar leitura, consultar, editar, excluir e fixar mensagens, limpar histórico |
| `client.Channels` | Criar, consultar, excluir e buscar canais, pré-visualizar mensagens, seguir canais e gerenciar notificações |
| `client.Contacts` | Listar, consultar, atualizar e bloquear contatos, verificar números e consultar mapeamentos de LID |
| `client.Events` | Enviar eventos em chats do WhatsApp |
| `client.Groups` | Gerenciar grupos, convites, configurações, participantes e solicitações |
| `client.Labels` | Criar, atualizar e excluir etiquetas, gerenciar etiquetas de chats e listar chats por etiqueta |
| `client.Media` | Converter áudio para Ogg Opus e vídeo para MP4, com retorno binário ou Base64 |
| `client.Presence` | Atualizar, consultar e assinar presença |
| `client.Profile` | Consultar o perfil da sessão, atualizar nome e recado, definir e remover a foto |
| `client.Proxy` | Consultar a URL de um proxy informado na requisição e testar conexão, HTTP, IP de saída e WebSocket |
| `client.Server` | Consultar ping, saúde, versão, ambiente e status, encerrar o servidor e coletar diagnósticos |
| `client.Status` | Publicar status do WhatsApp em texto, imagem, áudio e vídeo, gerar IDs e excluir publicações |
| `webhooks.NewHandler` | Receber mensagens com validação HMAC e deduplicação |

Os tipos de cada operação ficam em `features/<recurso>`. Respostas sem estrutura definida no OpenAPI podem ser retornadas como `json.RawMessage`.

Os métodos exportados têm documentação GoDoc. Na raiz do repositório, consulte um método ou liste a API de um recurso com `go doc`:

```sh
go doc ./features/messages API.SendPoll
go doc -all ./features/chats
```

## Guias

- [Subir o WAHA local e conectar uma sessão](.docs/waha-local.md)
- [Receber mensagens por webhook](.docs/webhooks.md)
- [Estrutura do SDK, erros e desenvolvimento](.docs/desenvolvimento.md)

## Licença

Este SDK é distribuído sob a [licença MIT](LICENSE).
