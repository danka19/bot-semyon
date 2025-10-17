package config

import (
    "errors"
    "os"
    "strconv"
    "strings"

    "github.com/joho/godotenv"
)

type Config struct {
    Token    string
    Debug    bool
    HTTPAddr string
}

// Load reads configuration from environment variables, optionally from .env
func Load() (Config, error) {
    _ = godotenv.Load(".env")

    token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
    if token == "" {
        return Config{}, errors.New("TELEGRAM_BOT_TOKEN not set")
    }

    debug := parseBool(os.Getenv("DEBUG"))

    port := strings.TrimSpace(os.Getenv("PORT"))
    if port == "" {
        port = "8080"
    }

    return Config{
        Token:    token,
        Debug:    debug,
        HTTPAddr: ":" + port,
    }, nil
}

func parseBool(s string) bool {
    if s == "" {
        return false
    }
    b, err := strconv.ParseBool(s)
    if err == nil {
        return b
    }
    if s == "1" || strings.EqualFold(s, "true") || strings.EqualFold(s, "yes") || strings.EqualFold(s, "on") {
        return true
    }
    return false
}

