package server

import (
	"fmt"
	"strings"
)

// ANSI escape codes for general-purpose logging (printInfo, printWarning, etc.)
const (
	reset   = "\033[0m"
	red     = "\033[31m"
	green   = "\033[32m"
	yellow  = "\033[33m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	cyan    = "\033[36m"
	white   = "\033[37m"
)

// userColors is the ANSI palette for chat usernames,
// kept separate from server log colors.
var userColors = []string{red, green, yellow, blue, magenta, cyan, white}

func printInfo(msg string) {
	fmt.Println(cyan + msg + reset)
}

func printSuccess(msg string) {
	fmt.Println(green + msg + reset)
}

func printWarning(msg string) {
	fmt.Println(yellow + msg + reset)
}

func printError(msg string) {
	fmt.Println(red + msg + reset)
}

func extractNameFromMessage(msg string) string {
	// assumes format: [timestamp][name]: message
	start := strings.Index(msg, "]") + 1
	end := strings.Index(msg[start:], "]")
	if start < 0 || end < 0 {
		return ""
	}
	nameWithBracket := msg[start : start+end+1]
	return strings.Trim(nameWithBracket, "[]")
}

func findClientColor(username string, s *Server) string {
	if col, ok := s.UserColors[username]; ok {
		return col
	}
	return ColorYellow
}

func printUsage() {
	fmt.Println("[USAGE]: ./TCPChat [$port] [--maxclients | -m <value>] [--color | -c]")
}
