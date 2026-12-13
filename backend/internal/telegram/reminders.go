package telegram

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
)

const reminderLead = 24 * time.Hour

func (b *Bot) RunReminders(ctx context.Context, catalog func() activity.Catalog, store *activity.Store) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for ctx.Err() == nil {
		b.sendDueReminders(ctx, time.Now(), catalog(), store)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (b *Bot) sendDueReminders(ctx context.Context, now time.Time, catalog activity.Catalog, store *activity.Store) {
	for _, item := range catalog.Activities {
		cutoff := item.StartsAt.Add(-reminderLead)
		if now.Before(cutoff) {
			break
		}
		if item.Example || item.Provisional || !now.Before(item.StartsAt) {
			continue
		}
		for _, user := range store.ReminderRecipients(item.ID, item.StartsAt, cutoff) {
			if ctx.Err() != nil {
				return
			}
			if !store.NeedsReminder(user, item.ID, item.StartsAt, cutoff) {
				continue
			}
			sendCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
			err := b.sendReminder(sendCtx, user, item)
			cancel()
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				var failure *apiError
				if !errors.As(err, &failure) || failure.code != http.StatusForbidden {
					slog.Warn("send Telegram reminder", "activity", item.ID, "error", err)
					if failure == nil || failure.code == http.StatusTooManyRequests || failure.code >= 500 {
						return
					}
					continue
				}
				// Telegram cannot deliver to a chat that has blocked the bot.
				slog.Info("Telegram blocked activity reminder", "activity", item.ID)
			} else {
				slog.Info("Telegram accepted activity reminder", "activity", item.ID)
			}
			if err := store.CompleteReminder(user, item.ID, item.StartsAt, cutoff); err != nil {
				slog.Error("save Telegram reminder delivery", "activity", item.ID, "error", err)
			}
		}
	}
}

func (b *Bot) sendReminder(ctx context.Context, user int64, item activity.Activity) error {
	link, err := url.Parse(b.miniAppURL)
	if err != nil {
		return err
	}
	query := link.Query()
	query.Set("itam_activity", item.ID)
	link.RawQuery = query.Encode()
	link.Fragment = ""

	button := "Открыть событие"
	if item.Kind == "course" {
		button = "Открыть курс"
	}
	start := item.StartsAt.In(time.FixedZone("MSK", 3*60*60)).Format("02.01.2006 15:04")
	text := "⏰ " + item.Title + "\nНачало: " + start + " МСК"
	if item.Location != "" {
		text += "\nМесто: " + item.Location
	}
	return b.call(ctx, "sendMessage", map[string]any{
		"chat_id": user,
		"text":    text,
		"reply_markup": map[string]any{
			"inline_keyboard": [][]map[string]any{
				{{"text": button, "web_app": map[string]string{"url": link.String()}}},
			},
		},
	}, nil)
}
