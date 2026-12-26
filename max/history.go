package main

import (
	"context"
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/EvilFreelancer/coddy-agent/sdk/messenger"
)

func historyButton(id string, page int, label string) map[string]string {
	return map[string]string{"type": "callback", "text": label, "payload": "history:" + id + ":" + strconv.Itoa(page)}
}

// historyCollapseButton brings a paged transcript back to the preview card.
func historyCollapseButton(id string) map[string]string {
	return map[string]string{"type": "callback", "text": "Свернуть", "payload": "history:" + id + ":p"}
}

func historyMenu(text string, buttons ...map[string]string) map[string]any {
	body := map[string]any{"text": text, "format": "html", "attachments": []any{}}
	if len(buttons) > 0 {
		body["attachments"] = []any{map[string]any{"type": "inline_keyboard", "payload": map[string]any{"buttons": [][]map[string]string{buttons}}}}
	}
	return body
}

func historyCard(client *messenger.Client, result messenger.CommandResult, confirmation string) map[string]any {
	h := result.History
	head := h.Title
	if confirmation != "" {
		head = confirmation
	}
	head = fmt.Sprintf("%s\nСообщений: %d", clipMAXText(head, 300), h.Total)
	var buttons []map[string]string
	body := html.EscapeString(result.Text)
	if h.Pages > 0 {
		head += fmt.Sprintf(" · Страница %d из %d", h.Page+1, h.Pages)
		body = historyBold(client, h.Text)
		if h.Page > 0 {
			buttons = append(buttons, historyButton(result.SessionID, h.Page-1, "← Новее"))
		}
		if h.HasMore {
			buttons = append(buttons, historyButton(result.SessionID, h.Page+1, "Старее →"))
		}
		buttons = append(buttons, historyCollapseButton(result.SessionID))
	} else if h.Total > 0 {
		if len(h.Lines) > 0 {
			var preview []string
			for _, line := range h.Lines {
				author := client.Setting("history_user_text")
				if line.Role == "assistant" {
					author = client.Setting("history_assistant_text")
				}
				if author == "" {
					author = line.Role
				}
				preview = append(preview, "<b>"+html.EscapeString(clipMAXText(author, 26))+"</b>: "+html.EscapeString(clipMAXText(strings.Join(strings.Fields(line.Text), " "), 200)))
			}
			body = strings.Join(preview, "\n")
		}
		buttons = append(buttons, historyButton(result.SessionID, 0, "Вся история"))
	}
	return historyMenu(html.EscapeString(head)+"\n\n"+body, buttons...)
}

func (a *maxAdapter) historyPage(ctx context.Context, client *messenger.Client, peer messenger.Peer, mid, key, id, value string) error {
	args := id + " " + value
	if value == "p" {
		// «Свернуть»: снова превью без номера страницы.
		args = id
	} else if page, err := strconv.Atoi(value); err != nil || page < 0 {
		return errMalformedUpdate
	}
	result, err := client.Command(ctx, messenger.CommandRequest{Peer: peer, Message: messenger.CommandMessage{Key: key, Name: "history", Arguments: args}})
	if err != nil {
		return err
	}
	if result.History == nil || result.SessionID != id {
		// Never overwrite a shared card with a denial for a different reader.
		return nil
	}
	return a.editMenu(ctx, client, mid, historyCard(client, result, ""))
}

// historyBold puts the speaker word of transcript lines in bold: the host
// builds the page text as plain "Пользователь: …" lines, and the card is sent
// as HTML. Labels come from the same channel settings the host used, so a
// renamed label stays bold. The rest of every line is HTML-escaped: markdown
// the model wrote in its reply stays literal text instead of turning bold.
func historyBold(client *messenger.Client, text string) string {
	var labels []string
	for _, key := range []string{"history_user_text", "history_assistant_text"} {
		if label := client.Setting(key); label != "" {
			labels = append(labels, label)
		}
	}
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		lines[index] = historyLineHTML(line, labels)
	}
	return strings.Join(lines, "\n")
}

func historyLineHTML(line string, labels []string) string {
	for _, label := range labels {
		if rest, ok := strings.CutPrefix(line, label+": "); ok {
			return "<b>" + html.EscapeString(label) + "</b>: " + html.EscapeString(rest)
		}
	}
	return html.EscapeString(line)
}
