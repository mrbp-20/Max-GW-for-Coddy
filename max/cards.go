package main

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"github.com/EvilFreelancer/coddy-agent/sdk/messenger"
	"github.com/mrbp-20/Max-GW-for-Coddy/internal/wire"
)

const maxPendingCardsKey = "max-card-pending"

func maxCardNoteKey(askID string) string   { return "max-card-note:" + askID }
func maxCardLabelsKey(askID string) string { return "max-card-labels:" + askID }

func (a *maxAdapter) answeredNote(ctx context.Context, client *messenger.Client, askID, choice string) string {
	var labels map[string]string
	if err := client.KVGet(ctx, maxCardLabelsKey(askID), &labels); err == nil {
		if label := strings.TrimSpace(labels[choice]); label != "" {
			return "Ответ: " + label
		}
	}
	return "Ответ получен."
}

func (a *maxAdapter) settleCardOnce(ctx context.Context, client *messenger.Client, askID string) error {
	var mid string
	if err := client.KVGet(ctx, maxCardKey(askID), &mid); err != nil {
		return err
	}
	if mid == "" {
		return finishCard(ctx, client, askID)
	}
	var note string
	if err := client.KVGet(ctx, maxCardNoteKey(askID), &note); err != nil {
		return err
	}
	query := url.Values{"message_id": {mid}, "disable_link_preview": {"true"}}
	if err := wire.JSON(ctx, client, "PUT", a.base+"/messages?"+query.Encode(), maxAuth(), map[string]any{
		"text": note, "attachments": []any{},
	}, nil); err != nil && !permanentUpdateError(err) {
		// The edit is queued independently of the already accepted answer.
		return nil
	}
	return finishCard(ctx, client, askID)
}

func finishCard(ctx context.Context, client *messenger.Client, askID string) error {
	for _, key := range []string{maxCardKey(askID), maxCardNoteKey(askID), maxCardLabelsKey(askID)} {
		if err := client.KVPut(ctx, key, ""); err != nil {
			return err
		}
	}
	return removePendingCard(ctx, client, askID)
}

func (a *maxAdapter) retryCards(ctx context.Context, client *messenger.Client) error {
	var pending []string
	if err := client.KVGet(ctx, maxPendingCardsKey, &pending); err != nil {
		return err
	}
	for _, askID := range pending {
		if err := a.settleCardOnce(ctx, client, askID); err != nil {
			return err
		}
	}
	return nil
}

func addPendingCard(ctx context.Context, client *messenger.Client, askID string) error {
	var pending []string
	if err := client.KVGet(ctx, maxPendingCardsKey, &pending); err != nil {
		return err
	}
	for _, existing := range pending {
		if existing == askID {
			return nil
		}
	}
	return client.KVPut(ctx, maxPendingCardsKey, append(pending, askID))
}

func removePendingCard(ctx context.Context, client *messenger.Client, askID string) error {
	var pending []string
	if err := client.KVGet(ctx, maxPendingCardsKey, &pending); err != nil {
		return err
	}
	kept := pending[:0]
	for _, existing := range pending {
		if existing != askID {
			kept = append(kept, existing)
		}
	}
	return client.KVPut(ctx, maxPendingCardsKey, kept)
}

// maxUserNameKey keeps the display name of a person who wrote to the bot: a
// permission card that names its sender should read as a name, not an id.
func maxUserNameKey(id string) string { return "max-user-name:" + id }

// rememberUserName stores the name of a person from an update. Best effort: a
// full KV store must not block an update.
func rememberUserName(ctx context.Context, client *messenger.Client, user maxUser) error {
	name := strings.TrimSpace(user.Name)
	if name == "" {
		name = strings.TrimSpace(strings.Join(nonEmpty(user.FirstName, user.LastName), " "))
	}
	if name == "" && user.Username != "" {
		name = "@" + strings.TrimPrefix(user.Username, "@")
	}
	if name == "" || user.UserID == 0 {
		return nil
	}
	return client.KVPut(ctx, maxUserNameKey(strconv.FormatInt(user.UserID, 10)), name)
}

// askText substitutes the host's English prefix for a permission request that
// came from a group or from a person who is not an administrator:
// "Conversation chat:-1000000000001, user 77 requested permission:\nRun: …".
// The ids say nothing to a person, so the card names the place and the person.
func (a *maxAdapter) askText(ctx context.Context, client *messenger.Client, request messenger.AskRequest) string {
	if request.Kind != "permission" {
		return request.Text
	}
	head, body, ok := strings.Cut(request.Text, "\n")
	if !ok {
		return request.Text
	}
	rest, ok := strings.CutPrefix(head, "Conversation ")
	if !ok {
		return request.Text
	}
	conversation, rest, ok := strings.Cut(rest, ", user ")
	if !ok {
		return request.Text
	}
	userID, ok := strings.CutSuffix(rest, " requested permission:")
	if !ok {
		return request.Text
	}
	return a.askPlace(ctx, client, conversation) + ", " + askWho(ctx, client, userID) + " просит разрешение:\n\n" + body
}

func (a *maxAdapter) askPlace(ctx context.Context, client *messenger.Client, conversation string) string {
	if id, ok := strings.CutPrefix(conversation, "user:"); ok {
		return "личная беседа (user_id " + id + ")"
	}
	id, ok := strings.CutPrefix(conversation, "chat:")
	if !ok {
		return conversation
	}
	if n, err := strconv.ParseInt(id, 10, 64); err == nil && n != 0 {
		if title := maxGroupTitle(ctx, client, a, maxUpdate{ChatID: n}); title != "" {
			return "группа «" + title + "» (chat_id " + id + ")"
		}
	}
	return "группа chat_id " + id
}

func askWho(ctx context.Context, client *messenger.Client, userID string) string {
	var name string
	if err := client.KVGet(ctx, maxUserNameKey(userID), &name); err == nil && strings.TrimSpace(name) != "" {
		return strings.TrimSpace(name) + " (user_id " + userID + ")"
	}
	return "пользователь user_id " + userID
}
