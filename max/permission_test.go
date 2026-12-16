package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/EvilFreelancer/coddy-agent/sdk/messenger"
	"github.com/mrbp-20/Max-GW-for-Coddy/testutil"
)

func TestMAXPermissionCardNamesTheGroupAndThePerson(t *testing.T) {
	host := &testutil.Host{
		KV: map[string]json.RawMessage{"max-user-name:77": json.RawMessage(`"Иван"`)},
		Fetch: func(messenger.FetchRequest) messenger.FetchResponse {
			return messenger.FetchResponse{Status: 200, Base64: base64.StdEncoding.EncodeToString([]byte(`{"title":"Тестовая группа"}`))}
		},
	}
	client := testutil.Client(host, nil)
	a := &maxAdapter{}
	a.init(client)
	request := messenger.AskRequest{
		Conversation: "chat:-1000000000001", UserID: "77", AskID: "ask_1", Kind: "permission",
		Text:    "Conversation chat:-1000000000001, user 77 requested permission:\nRun: run_command\n\nArguments: {\"command\":\"ls -la\"}",
		Options: []messenger.AskOption{{ID: "allow", Label: "Allow"}},
	}
	got := a.askText(context.Background(), client, request)
	for _, want := range []string{
		"группа «Тестовая группа» (chat_id -1000000000001)",
		"Иван (user_id 77)",
		`Arguments: {"command":"ls -la"}`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("card text %q, want %q", got, want)
		}
	}
}

func TestMAXPermissionCardWithoutNamesFallsBackToIDs(t *testing.T) {
	client := testutil.Client(&testutil.Host{}, nil)
	a := &maxAdapter{}
	a.init(client)
	request := messenger.AskRequest{Kind: "permission", Text: "Conversation chat:-1000000000001, user 77 requested permission:\nRun: run_command"}
	got := a.askText(context.Background(), client, request)
	if !strings.Contains(got, "группа chat_id -1000000000001") || !strings.Contains(got, "пользователь user_id 77") {
		t.Fatalf("card text %q", got)
	}
}
