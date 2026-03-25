package config

import "os"

type Config struct {
	HTTPAddr          string
	JWTSecret         string
	LogLevel          string
	LogFormat         string
	ConferenceBaseURL string
}

func Load() Config {
	return Config{
		HTTPAddr:          defaultString(os.Getenv("HTTP_ADDR"), ":8080"),
		JWTSecret:         defaultString(os.Getenv("JWT_SECRET"), "room-booking-secret"),
		LogLevel:          defaultString(os.Getenv("LOG_LEVEL"), "info"),
		LogFormat:         defaultString(os.Getenv("LOG_FORMAT"), "text"),
		ConferenceBaseURL: defaultString(os.Getenv("CONFERENCE_BASE_URL"), "https://conference.mock.local/meetings"),
	}
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}
