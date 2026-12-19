# Receber mensagens do WAHA

O receptor funciona como um `http.Handler`. Registre-o no servidor da sua aplicação e configure a sessão WAHA para entregar eventos `message` nessa URL. O segredo do webhook é configurado em `hmac.key` no WAHA e em `Options.Secret` no receptor.

## Exemplo de receptor

Defina `WAHA_WEBHOOK_SECRET` no ambiente do processo e execute o programa abaixo no módulo da sua aplicação.

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/dan-3200/waha-go-sdk/features/webhooks"
)

func main() {
	handler, err := webhooks.NewHandler(webhooks.Options{
		Secret: os.Getenv("WAHA_WEBHOOK_SECRET"),
		OnMessage: func(_ context.Context, event webhooks.MessageEvent) error {
			log.Printf("mensagem recebida: sessão=%s id=%s", event.Session, event.Message.ID)
			return nil
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/webhooks/waha", handler)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
```

Se o WAHA estiver no Docker Desktop e o receptor estiver no host, use `http://host.docker.internal:8080/webhooks/waha` na configuração do WAHA. A URL precisa ser alcançável a partir do processo que executa o WAHA. Em uma sessão existente, preserve os outros campos e webhooks ao atualizar `config.webhooks`.

Para verificar a integração, mande uma mensagem de outro número para o WhatsApp pareado. O exemplo registra o ID e a sessão da mensagem recebida.

## Assinatura, deduplicação e novas tentativas

- O handler valida `X-Webhook-Hmac` como HMAC-SHA512 do corpo original. Assinatura inválida recebe `401`.
- A chave de deduplicação é a combinação de `event.Session` e `event.Message.ID`. Uma entrega concluída recebe `204`. Repetições concluídas também recebem `204`, sem nova chamada a `OnMessage`.
- Se o callback falhar ou outra entrega da mesma mensagem estiver em processamento, o handler responde `503`. Configure novas tentativas na sessão WAHA para reaproveitar esse comportamento.
- O armazenamento padrão é em memória, por processo, com retenção de 24 horas. Para compartilhar a deduplicação entre réplicas ou sobreviver a reinícios, forneça uma implementação persistente de `webhooks.Deduplicator`.
- No aplicativo, retorne `nil` em `OnMessage` após concluir o processamento ou registrar o evento de forma durável. Vincule efeitos de negócio, como criar um pedido, a uma chave idempotente para que uma falha entre o efeito e a confirmação possa ser recuperada.

## Referências

- [Webhooks, assinatura e novas tentativas no WAHA](https://waha.devlike.pro/docs/how-to/events/)
