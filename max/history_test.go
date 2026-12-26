package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/EvilFreelancer/coddy-agent/sdk/messenger"
	"github.com/mrbp-20/Max-GW-for-Coddy/testutil"
)

func TestMAXHistoryRequiresGroupClickAndChecksReader(t *testing.T) {
	var queries []string
	host := &testutil.Host{Command: func(req messenger.CommandRequest) messenger.CommandResult {
		queries = append(queries, req.Message.Name+" "+req.Message.Arguments)
		if req.Message.Name == "resume" {
			return messenger.CommandResult{Kind: "answer", SessionID: "sess_a", Text: "Выбрана сессия Winter"}
		}
		if req.Peer.UserID != "42" {
			return messenger.CommandResult{Kind: "answer", Text: "Нет доступа"}
		}
		h := &messenger.HistoryPage{Title: "Winter", Total: 20, HasMore: true}
		if req.Message.Arguments == "sess_a" {
			h.Lines = []messenger.HistoryLine{{Role: "assistant", Text: "private preview"}}
		} else {
			if req.Peer.ChatID != "7" || !req.Peer.IsGroup {
				t.Fatalf("lost group: %+v", req.Peer)
			}
			h.Text = "older messages"
			h.Pages = 2
		}
		return messenger.CommandResult{Kind: "answer", SessionID: "sess_a", History: h}
	}}
	client := testutil.Client(host, nil)
	a := &maxAdapter{}
	a.init(client)
	for _, kind := range []string{"dialog", "chat"} {
		if err := a.command(t.Context(), client, a.peer(maxUser{UserID: 42}, 7, kind), "msg", "resume", "sess_a"); err != nil {
			t.Fatal(err)
		}
		body := host.LastFetch(t).JSONBody
		if !strings.Contains(body, "history:sess_a:0") || strings.Contains(body, "private preview") != (kind == "dialog") {
			t.Fatalf("%s: %s", kind, body)
		}
	}
	if strings.Join(queries, ",") != "resume sess_a,history sess_a,resume sess_a" {
		t.Fatalf("unexpected reads %v", queries)
	}
	click := func(user string) {
		t.Helper()
		update := maxUpdate{UpdateType: "message_callback", Message: json.RawMessage(`{"recipient":{"chat_id":7,"chat_type":"chat"},"body":{"mid":"card"}}`), Callback: json.RawMessage(`{"callback_id":"cb","user":{"user_id":` + user + `},"payload":"history:sess_a:0"}`)}
		if err := a.handleUpdate(t.Context(), client, update); err != nil {
			t.Fatal(err)
		}
	}
	click("99")
	if fetches := maxFetches(t, host); len(fetches) != 3 || !strings.Contains(fetches[2].URL, "/answers?") {
		t.Fatal("a different reader changed a shared card")
	}
	click("42")
	fetches := maxFetches(t, host)
	if len(fetches) != 5 || fetches[3].Method != "PUT" || !strings.Contains(fetches[3].URL, "message_id=card") || !strings.Contains(fetches[3].JSONBody, "older messages") || !strings.Contains(fetches[3].JSONBody, "history:sess_a:1") || queries[4] != "history sess_a 0" {
		t.Fatalf("page %v %+v", queries, fetches)
	}
}

func historyCardText(t *testing.T, card map[string]any) (string, string) {
	t.Helper()
	text, _ := card["text"].(string)
	format, _ := card["format"].(string)
	return text, format
}

func TestMAXHistoryBoldensTheSpeakerLabels(t *testing.T) {
	client := testutil.Client(&testutil.Host{}, map[string]string{
		"history_user_text": "Пользователь", "history_assistant_text": "Ассистент",
	})
	page := messenger.CommandResult{Kind: "answer", SessionID: "sess_a", History: &messenger.HistoryPage{
		Title: "Тема", Total: 40, Page: 0, Pages: 2, HasMore: true,
		Text: "Ассистент: привет\n\nПользователь: здравствуй",
	}}
	text, format := historyCardText(t, historyCard(client, page, ""))
	if !strings.Contains(text, "<b>Ассистент</b>: привет") || !strings.Contains(text, "<b>Пользователь</b>: здравствуй") {
		t.Fatalf("page %q", text)
	}
	if format != "html" {
		t.Fatalf("format %q", format)
	}
	preview := messenger.CommandResult{Kind: "answer", SessionID: "sess_a", History: &messenger.HistoryPage{
		Title: "Тема", Total: 3,
		Lines: []messenger.HistoryLine{{Role: "assistant", Text: "ответ"}, {Role: "user", Text: "вопрос"}},
	}}
	text, _ = historyCardText(t, historyCard(client, preview, ""))
	if !strings.Contains(text, "<b>Ассистент</b>: ответ") || !strings.Contains(text, "<b>Пользователь</b>: вопрос") {
		t.Fatalf("preview %q", text)
	}
}

func TestMAXHistoryKeepsTheMessageMarkdownLiteral(t *testing.T) {
	client := testutil.Client(&testutil.Host{}, map[string]string{
		"history_user_text": "Пользователь", "history_assistant_text": "Ассистент",
	})
	page := messenger.CommandResult{Kind: "answer", SessionID: "sess_a", History: &messenger.HistoryPage{
		Title: "Тема", Total: 40, Page: 0, Pages: 2,
		Text: "Ассистент: обложка отправлена: **cover.png**\nЧто на ней:\n- **Тёмный градиент** <тег>\nПользователь: 2 * 2 < 5",
	}}
	text, _ := historyCardText(t, historyCard(client, page, ""))
	for _, want := range []string{"**cover.png**", "**Тёмный градиент**", "&lt;тег&gt;", "2 * 2 &lt; 5"} {
		if !strings.Contains(text, want) {
			t.Fatalf("card %q, want %q", text, want)
		}
	}
	if strings.Contains(text, "<тег>") {
		t.Fatalf("a raw tag survived: %q", text)
	}
}

func TestMAXHistoryCollapseReturnsToPreview(t *testing.T) {
	var queries []string
	host := &testutil.Host{Command: func(req messenger.CommandRequest) messenger.CommandResult {
		queries = append(queries, req.Message.Name+" "+req.Message.Arguments)
		if req.Message.Arguments == "sess_a" {
			return messenger.CommandResult{Kind: "answer", SessionID: "sess_a", History: &messenger.HistoryPage{
				Title: "Тема", Total: 20, HasMore: true,
				Lines: []messenger.HistoryLine{{Role: "assistant", Text: "preview line"}},
			}}
		}
		return messenger.CommandResult{Kind: "answer", SessionID: "sess_a", History: &messenger.HistoryPage{
			Title: "Тема", Total: 20, Page: 0, Pages: 2, HasMore: true, Text: "page text",
		}}
	}}
	client := testutil.Client(host, nil)
	a := &maxAdapter{}
	a.init(client)

	pageCard := historyCard(client, messenger.CommandResult{Kind: "answer", SessionID: "sess_a", History: &messenger.HistoryPage{
		Title: "Тема", Total: 20, Page: 0, Pages: 2, HasMore: true, Text: "page text",
	}}, "")
	if raw, err := json.Marshal(pageCard); err != nil || !strings.Contains(string(raw), `"history:sess_a:p"`) || !strings.Contains(string(raw), "Свернуть") {
		t.Fatalf("page card has no collapse button: %s %v", raw, err)
	}

	update := maxUpdate{
		UpdateType: "message_callback",
		Message:    json.RawMessage(`{"recipient":{"chat_id":7,"chat_type":"chat"},"body":{"mid":"card"}}`),
		Callback:   json.RawMessage(`{"callback_id":"cb","user":{"user_id":42},"payload":"history:sess_a:p"}`),
	}
	if err := a.handleUpdate(t.Context(), client, update); err != nil {
		t.Fatal(err)
	}
	if strings.Join(queries, ",") != "history sess_a" {
		t.Fatalf("queries %v", queries)
	}
	fetches := maxFetches(t, host)
	var card *messenger.FetchRequest
	for i := range fetches {
		if fetches[i].Method == "PUT" {
			card = &fetches[i]
		}
	}
	if card == nil || !strings.Contains(card.URL, "message_id=card") || !strings.Contains(card.JSONBody, "preview line") || !strings.Contains(card.JSONBody, "Вся история") {
		t.Fatalf("collapse %+v", fetches)
	}
}
