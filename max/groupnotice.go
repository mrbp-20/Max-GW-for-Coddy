package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/EvilFreelancer/coddy-agent/sdk/messenger"
)

// whoUnknown is what a letter says about the person when the platform sent
// none. MAX drops the user object from bot_added and bot_removed from
// 10.12.2026, and a line that simply disappears leaves the reader guessing
// whether the bot lost the name itself.
const whoUnknown = "платформа не сообщает — с 10.12.2026 объект user в этом событии не приходит"

// maxPerson names the person an update came from, so a notification reads as
// something a human wrote rather than as an id.
func maxPerson(u *maxUser) string {
	if u == nil {
		return ""
	}
	name := strings.TrimSpace(u.Name)
	if name == "" {
		name = strings.TrimSpace(strings.Join(nonEmpty(u.FirstName, u.LastName), " "))
	}
	if name == "" && u.Username != "" {
		name = "@" + strings.TrimPrefix(u.Username, "@")
	}
	switch {
	case name == "" && u.UserID == 0:
		return ""
	case name == "":
		return fmt.Sprintf("user_id %d", u.UserID)
	default:
		return fmt.Sprintf("%s (user_id %d)", name, u.UserID)
	}
}

func nonEmpty(parts ...string) []string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, strings.TrimSpace(p))
		}
	}
	return out
}

// maxGroupTitle reads the chat title from the update when the platform sends
// one, and asks the platform otherwise: bot_added carries no title.
func maxGroupTitle(ctx context.Context, client *messenger.Client, a *maxAdapter, update maxUpdate) string {
	if update.Chat != nil && strings.TrimSpace(update.Chat.Title) != "" {
		return strings.TrimSpace(update.Chat.Title)
	}
	if update.ChatID == 0 {
		return ""
	}
	var chat struct {
		Title string `json:"title"`
	}
	if err := client.JSON(ctx, "GET", a.base+"/chats/"+strconv.FormatInt(update.ChatID, 10), maxAuth(), nil, &chat); err != nil {
		return ""
	}
	return strings.TrimSpace(chat.Title)
}

// groupEvent turns a group membership change into a letter to each admin of
// the channel. Nothing is said in the group itself: the bot either works there
// or stays silent.
func (a *maxAdapter) groupEvent(ctx context.Context, client *messenger.Client, update maxUpdate, kind string) error {
	a.init(client)
	chatID := update.ChatID
	if chatID == 0 {
		return nil
	}
	place := strconv.FormatInt(chatID, 10)
	if title := maxGroupTitle(ctx, client, a, update); title != "" {
		place = fmt.Sprintf("«%s» (chat_id %d)", title, chatID)
	}
	who := maxPerson(update.User)
	if who == "" {
		who = whoUnknown
	}
	var text string
	if kind == "added" {
		text = "Меня добавили в группу.\nГруппа: " + place + "\nПригласил: " + who + "\n" +
			"Группа работает по политике канала: запись в extensions.channels.max-messenger/main.chats задаёт access и workspace (абсолютный путь), без записи действует default_access."
	} else {
		text = "Меня удалили из группы.\nГруппа: " + place + "\nУдалил: " + who + "\nВ этой беседе я больше не работаю."
	}
	admins, err := client.Admins(ctx)
	if err != nil {
		return nil
	}
	for _, id := range admins {
		peer := messenger.Peer{UserID: id, TargetID: "user:" + id}
		_, _ = a.sendMessage(ctx, client, peer, "", map[string]any{"text": text})
	}
	return nil
}
