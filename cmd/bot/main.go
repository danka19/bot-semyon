package main

import (
    "context"
    "errors"
    "log"
    "os"
    "os/signal"
    "syscall"

    "bot-semyon/internal/bot"
    "bot-semyon/internal/config"
    "bot-semyon/internal/http"
)

func main() {
    logger := log.New(os.Stdout, "", log.LstdFlags)

    cfg, err := config.Load()
    if err != nil {
        logger.Fatalf("config error: %v", err)
    }

    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    srv := http.New(cfg.HTTPAddr, logger)
    go srv.Start(ctx)

    b, err := bot.New(cfg.Token, cfg.Debug, logger)
    if err != nil {
        logger.Fatalf("bot init error: %v", err)
    }

    if err := b.Start(ctx); err != nil && !errors.Is(err, context.Canceled) {
        logger.Printf("bot stopped: %v", err)
    }

    logger.Println("shutdown complete")
}

