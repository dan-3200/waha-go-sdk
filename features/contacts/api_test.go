package contacts_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/dan-3200/waha-go-sdk/features/contacts"
	"github.com/dan-3200/waha-go-sdk/internal/httpmock"
)

func TestSDKReadContacts(t *testing.T) {
	ctx := context.Background()
	zero := 0
	list := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Status: http.StatusOK, Response: `[]`,
		Path: "/api/contacts/all?limit=0&offset=0&session=default&sortBy=name&sortOrder=asc",
	})
	items, err := list.Contacts.List(ctx, "default", contacts.ListOptions{
		Limit: &zero, Offset: &zero, SortBy: "name", SortOrder: "asc",
	})
	if err != nil || string(items) != "[]" {
		t.Fatalf("List = %s, %v", items, err)
	}

	exists := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Status: http.StatusOK,
		Path:     "/api/contacts/check-exists?phone=%2B123&session=default",
		Response: `{"chatId":"123@lid","pn":null,"numberExists":true}`,
	})
	result, err := exists.Contacts.CheckExists(ctx, "default", "+123")
	if err != nil || result == nil || !result.NumberExists || result.ChatID == nil || result.PN != nil {
		t.Fatalf("CheckExists = %+v, %v", result, err)
	}

	refresh := false
	picture := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Status: http.StatusOK, Response: `{"profilePictureURL":null}`,
		Path: "/api/contacts/profile-picture?contactId=a%26b&refresh=false&session=default",
	})
	_, err = picture.Contacts.ProfilePicture(ctx, "default", "a&b", contacts.ProfilePictureOptions{Refresh: &refresh})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSDKWriteContacts(t *testing.T) {
	ctx := context.Background()
	update := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPut, Status: http.StatusOK, Response: `{"success":true}`,
		Path: "/api/a%2Fb/contacts/id%3Fx", Body: `{"firstName":"Ada","lastName":""}`,
	})
	result, err := update.Contacts.Update(ctx, "a/b", "id?x", contacts.UpdateRequest{FirstName: "Ada"})
	if err != nil || result == nil || !result.Success {
		t.Fatalf("Update = %+v, %v", result, err)
	}

	block := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodPost, Status: http.StatusCreated, Path: "/api/contacts/block",
		Body: `{"session":"default","contactId":"123@lid"}`,
	})
	if err := block.Contacts.Block(ctx, contacts.ContactRequest{Session: "default", ContactID: "123@lid"}); err != nil {
		t.Fatal(err)
	}
}

func TestSDKListLIDs(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/team%2Fprod/lids?limit=10&offset=0",
		Status: http.StatusOK, Response: `[{"lid":"123@lid","pn":"456@c.us"},{"lid":"789@lid","pn":null}]`,
	})
	limit, offset := 10, 0
	result, err := client.Contacts.ListLIDs(context.Background(), "team/prod", contacts.ListLIDsOptions{
		Limit: &limit, Offset: &offset,
	})
	if err != nil || len(result) != 2 {
		t.Fatalf("ListLIDs = %+v, %v", result, err)
	}

	if result[0].LID == nil || *result[0].LID != "123@lid" ||
		result[0].PN == nil || *result[0].PN != "456@c.us" || result[1].PN != nil {
		t.Fatalf("unexpected LID mappings: %+v", result)
	}
}

func TestSDKCountLIDs(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/lids/count",
		Status: http.StatusOK, Response: `{"count":2}`,
	})
	result, err := client.Contacts.CountLIDs(context.Background(), "default")
	if err != nil || result == nil || result.Count != 2 {
		t.Fatalf("CountLIDs = %+v, %v", result, err)
	}
}

func TestSDKGetPhoneByLID(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/lids/123@lid",
		Status: http.StatusOK, Response: `{"lid":"123@lid","pn":"456@c.us"}`,
	})
	result, err := client.Contacts.GetPhoneByLID(context.Background(), "default", "123@lid")
	if err != nil || result == nil || result.PN == nil || *result.PN != "456@c.us" {
		t.Fatalf("GetPhoneByLID = %+v, %v", result, err)
	}
}

func TestSDKGetLIDByPhone(t *testing.T) {
	client := httpmock.NewClient(t, httpmock.Exchange{
		Method: http.MethodGet, Path: "/api/default/lids/pn/456@c.us",
		Status: http.StatusOK, Response: `{"lid":"123@lid","pn":"456@c.us"}`,
	})
	result, err := client.Contacts.GetLIDByPhone(context.Background(), "default", "456@c.us")
	if err != nil || result == nil || result.LID == nil || *result.LID != "123@lid" {
		t.Fatalf("GetLIDByPhone = %+v, %v", result, err)
	}
}
