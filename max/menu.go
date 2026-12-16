package main

import (
	"context"

	"github.com/EvilFreelancer/coddy-agent/sdk/messenger"
)

// botMenuCommand is one row of the hint list the MAX client shows when a
// person types "/". The platform bounds the list: at most 32 commands, a name
// of 1..64 characters and a description of 1..128.
type botMenuCommand struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// maxBotCommands is the same list the old gateway published: every command the
// bot dispatches, so the menu never promises something the bot ignores. MAX
// keeps one list per bot and shows it in a group as well; a command a person
// may not run simply answers that it is for the admins.
func maxBotCommands() []botMenuCommand {
	return []botMenuCommand{
		{Name: "start", Description: "Приветствие и краткое знакомство"},
		{Name: "help", Description: "Список команд и легенда"},
		{Name: "model", Description: "Сменить модель — только админам"},
		{Name: "stop", Description: "Остановить текущую работу"},
		{Name: "agent", Description: "Режим работы: все инструменты — админам"},
		{Name: "plan", Description: "Режим плана: только чтение и план — админам"},
		{Name: "ask", Description: "Режим вопросов: ответы без правок — админам"},
		{Name: "context", Description: "Сколько занято в контексте"},
		{Name: "goal", Description: "Работать над целью до готовности"},
		{Name: "resume", Description: "Продолжить другую беседу — только админам"},
		{Name: "clear", Description: "Начать новую беседу — только админам"},
	}
}

// publishCommands replaces the messenger's hint list with maxBotCommands. A
// refused publish is not a failure: the bot answers without hints and publishes
// again at the next start.
func (a *maxAdapter) publishCommands(ctx context.Context, client *messenger.Client) error {
	body := map[string]any{"commands": maxBotCommands()}
	return client.JSON(ctx, "PATCH", a.base+"/me/commands", maxAuth(), body, nil)
}
