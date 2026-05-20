package telegram

import (
	"context"
	"fmt"

	"github.com/mymmrac/telego"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// SyncCommandsToTelegram calls the Telegram Bot API setMyCommands with the given
// enabled commands. The bot token is used server-side only and never logged.
func SyncCommandsToTelegram(ctx context.Context, token string, commands []store.ChannelCommandData) error {
	if token == "" {
		return fmt.Errorf("bot token is empty")
	}

	// Create a one-shot bot instance — no polling, just a single API call.
	bot, err := telego.NewBot(token)
	if err != nil {
		return fmt.Errorf("create bot for sync: %w", err)
	}

	tgCmds := make([]telego.BotCommand, 0, len(commands))
	for _, c := range commands {
		if !c.Enabled {
			continue
		}
		tgCmds = append(tgCmds, telego.BotCommand{
			Command:     c.Command,
			Description: c.Description,
		})
	}

	params := &telego.SetMyCommandsParams{
		Commands: tgCmds,
	}

	if err := bot.SetMyCommands(ctx, params); err != nil {
		return fmt.Errorf("setMyCommands: %w", err)
	}

	return nil
}
