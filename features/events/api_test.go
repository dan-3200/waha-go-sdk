package events_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/events"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSend(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Path: "/api/team%2Fprod/events", Status: http.StatusCreated,
		Body: `{"chatId":"123@g.us","reply_to":"previous","event":{"name":"Planning","description":"Agenda",` +
			`"startTime":2063137000,"endTime":2063140600,"location":{"name":"Office"},"extraGuestsAllowed":false}}`,
		Response: `{"id":{"_serialized":"event-id"},"timestamp":2063130000}`,
	})
	endTime, extraGuests := int64(2063140600), false
	result, err := client.Events.Send(context.Background(), "team/prod", events.SendRequest{
		ChatID: "123@g.us", ReplyTo: "previous",
		Event: events.Event{
			Name: "Planning", Description: "Agenda", StartTime: 2063137000, EndTime: &endTime,
			Location: &events.Location{Name: "Office"}, ExtraGuestsAllowed: &extraGuests,
		},
	})
	if err != nil || result == nil || result.ID != "event-id" {
		t.Fatalf("Send = %+v, %v", result, err)
	}
}
