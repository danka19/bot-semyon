package bot

import (
    "context"
    "log"

    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
    api    *tgbotapi.BotAPI
    logger *log.Logger
}

func New(token string, debug bool, logger *log.Logger) (*Bot, error) {
    api, err := tgbotapi.NewBotAPI(token)
    if err != nil {
        return nil, err
    }
    api.Debug = debug
    return &Bot{api: api, logger: logger}, nil
}

func (b *Bot) Start(ctx context.Context) error {
    u := tgbotapi.NewUpdate(0)
    u.Timeout = 30

    updates := b.api.GetUpdatesChan(u)
    b.logger.Printf("Authorized on account @%s", b.api.Self.UserName)

    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case update := <-updates:
            if update.Message == nil {
                continue
            }

            if update.Message.IsCommand() {
                b.handleCommand(update)
                continue
            }

            msg := tgbotapi.NewMessage(update.Message.Chat.ID, update.Message.Text)
            if _, err := b.api.Send(msg); err != nil {
                b.logger.Printf("send error: %v", err)
            }
        }
    }
}

func (b *Bot) handleCommand(update tgbotapi.Update) {
    chatID := update.Message.Chat.ID
    switch update.Message.Command() {
    case "start":
        msg := tgbotapi.NewMessage(chatID, "Привет! Я телеграм-бот на Go. Напиши мне — я повторю твоё сообщение.")
        _, _ = b.api.Send(msg)
    case "help":
        msg := tgbotapi.NewMessage(chatID, "Доступные команды:\n/start — приветствие\n/help — помощь")
        _, _ = b.api.Send(msg)
    default:
        msg := tgbotapi.NewMessage(chatID, "Неизвестная команда. Попробуй /help.")
        _, _ = b.api.Send(msg)
    }
}

