package server

import "time"

const (
	DefaultPort       = "8989"
	defaultMaxClients = 10

	defaultGroup = "general"

	maxNameLength    = 14
	maxGroupLength   = 25
	maxMessageLength = 1024
	messageInterval  = 50 * time.Millisecond
	floodThreshold   = 5

	// ANSI codes
	ansiBold         = "\033[1m"
	ansiReset        = "\033[0m"
	colorMagenta     = "\033[35m"
	ColorLightOrange = "\033[38;5;215m"

	clearScreen = "\033[3J\033[H\033[2J"
)
