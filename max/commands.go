package main

import (
	"context"
	"fmt"
	"html"
	"net/url"
	"strconv"
	"strings"

	"github.com/EvilFreelancer/coddy-agent/sdk/messenger"
	"github.com/mrbp-20/Max-GW-for-Coddy/internal/wire"
)

const commandPageSize = 10

func requestCommand(ctx context.Context, client *messenger.Client, peer messenger.Peer, key, name, arguments string, page int) (messenger.CommandResult, error) {
	msg := messenger.CommandMessage{Key: key, Name: name, Arguments: arguments}
	if name == "resume" {
		msg.Page = page
		msg.PageSize = commandPageSize
	}
	result, err := client.Command(ctx, messenger.CommandRequest{Peer: peer, Message: msg})
	// A host older than the paged resume menu labels every session by its first
	// user message; a group must not see those titles.
	if peer.IsGroup && name == "resume" && result.Pages == 0 {
		for i := range result.Options {
			result.Options[i].Label = result.Options[i].ID
		}
	}
	return result, err
}

func (a *maxAdapter) command(ctx context.Context, client *messenger.Client, peer messenger.Peer, key, name, arguments string) error {
	result, err := requestCommand(ctx, client, peer, key, name, arguments, 0)
	if err != nil {
		return err
	}
	if result.Kind == "options" {
		current := a.currentOption(ctx, client, peer, key, result.Name)
		_, err = a.sendMessage(ctx, client, peer, "", commandMenu(result, 0, arguments != "", current))
		return err
	}
	if name == "resume" && result.SessionID != "" {
		if peer.IsGroup {
			// A group must explicitly ask to publish transcript text, and the
			// host keeps session titles out of group answers.
			confirmation := client.Setting("resumed_template")
			if confirmation == "" {
				confirmation = "Выбрана сессия {title}."
			}
			body := historyMenu(html.EscapeString(strings.ReplaceAll(confirmation, "{title}", result.SessionID)), historyButton(result.SessionID, 0, "Показать историю в группе"))
			_, err = a.sendMessage(ctx, client, peer, "", body)
			return err
		}
		// The switch already succeeded. If the preview fails, still confirm
		// the new binding without retrying the switch.
		preview, err := client.Command(ctx, messenger.CommandRequest{Peer: peer, Message: messenger.CommandMessage{Key: key, Name: "history", Arguments: result.SessionID}})
		if err == nil && preview.History != nil {
			_, err = a.sendMessage(ctx, client, peer, "", historyCard(client, preview, result.Text))
			return err
		}
	}
	if result.History != nil {
		_, err = a.sendMessage(ctx, client, peer, "", historyCard(client, result, ""))
		return err
	}
	if result.Text == "" {
		return nil
	}
	_, err = a.Send(ctx, client, messenger.SendRequest{Peer: peer, Key: key, Text: result.Text, Format: result.Format})
	return err
}

// Refresh the menu from the host on every click, including after a policy
// reload. Never replay a search here: a single remaining match would bind it.
func (a *maxAdapter) changePage(ctx context.Context, client *messenger.Client, peer messenger.Peer, mid, key, name, value string) error {
	page, err := strconv.Atoi(value)
	if err != nil || page < 0 || (name != "model" && name != "resume") {
		return errMalformedUpdate
	}
	result, err := requestCommand(ctx, client, peer, key, name, "", page)
	if err != nil {
		return err
	}
	if result.Kind != "options" || result.Name != name || len(result.Options) == 0 {
		return nil
	}
	body := commandMenu(result, page, false, a.currentOption(ctx, client, peer, key, name))
	return a.editMenu(ctx, client, mid, body)
}

func (a *maxAdapter) editMenu(ctx context.Context, client *messenger.Client, mid string, body map[string]any) error {
	return wire.JSON(ctx, client, "PUT", a.base+"/messages?message_id="+url.QueryEscape(mid)+"&disable_link_preview=true", maxAuth(), body, nil)
}

func commandMenu(result messenger.CommandResult, page int, filtered bool, current string) map[string]any {
	options := result.Options
	total, pages := result.Total, result.Pages
	if pages > 0 {
		page = result.Page
	} else if len(options) > 0 {
		total = len(options)
		pages = (total-1)/commandPageSize + 1
		page = min(page, pages-1)
		start := page * commandPageSize
		options = options[start:min(start+commandPageSize, total)]
	}
	var rows [][]map[string]string
	button := func(label, payload string) map[string]string {
		return map[string]string{"type": "callback", "text": clipMAXText(label, 128), "payload": payload}
	}
	for _, option := range options {
		label := option.Label
		if result.Name == "resume" {
			// The host labels every session this chat already owns as "this
			// chat"; a tick on the active one says that better and once.
			label = strings.TrimPrefix(label, "["+resumeHereLabel+"] ")
		}
		if current != "" && option.ID == current {
			label = "✓ " + label
		}
		rows = append(rows, []map[string]string{button(label, "command:"+result.Name+":"+option.ID)})
	}
	text := result.Text
	if filtered && len(options) < total {
		text += fmt.Sprintf("\nПоказаны первые %d из %d. Уточните запрос /resume.", len(options), total)
	} else if pages > 1 {
		text += fmt.Sprintf(" (%d/%d)", page+1, pages)
		var nav []map[string]string
		prefix := "page:" + result.Name + ":"
		if page > 0 {
			nav = append(nav, button("← Назад", prefix+strconv.Itoa(page-1)))
		}
		if page+1 < pages {
			nav = append(nav, button("Дальше →", prefix+strconv.Itoa(page+1)))
		}
		rows = append(rows, nav)
	}
	return map[string]any{"text": text, "attachments": []any{map[string]any{"type": "inline_keyboard", "payload": map[string]any{"buttons": rows}}}}
}

// The host does not mark the active entry in the options of /model and
// /resume: the list is drawn here, so the tick comes from the host's /context
// reply. contextModelLabel matches the context_model_template setting in
// manifest.json, resumeHereLabel the resume_here_text setting.
const (
	contextModelLabel = "Модель: "
	resumeHereLabel   = "этот чат"
)

// currentOption returns the id of the active model (/model) or session
// (/resume) for the tick in the list, or "" when the host did not say.
func (a *maxAdapter) currentOption(ctx context.Context, client *messenger.Client, peer messenger.Peer, key, name string) string {
	if name != "model" && name != "resume" {
		return ""
	}
	result, err := client.Command(ctx, messenger.CommandRequest{Peer: peer, Message: messenger.CommandMessage{Key: key + ":context", Name: "context"}})
	if err != nil {
		return ""
	}
	if name == "resume" {
		return result.SessionID
	}
	return contextModelOf(result.Text)
}

// contextModelOf reads the model id out of a /context reply.
func contextModelOf(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), contextModelLabel); ok {
			return strings.TrimSpace(rest)
		}
	}
	return ""
}
