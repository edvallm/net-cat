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
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	colorBlue = "\033[34m"
	colorCyan = "\033[36m"

	clearScreen = "\033[3J\033[H\033[2J"
)
