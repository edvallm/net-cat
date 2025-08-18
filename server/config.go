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
)
