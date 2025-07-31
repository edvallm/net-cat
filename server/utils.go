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
	// expects "[timestamp][name]: message"
	// find first closing bracket
	i1 := strings.Index(msg, "]")
	if i1 < 0 {
		return ""
	}
	// find next closing bracket after that
	i2 := strings.Index(msg[i1+1:], "]")
	if i2 < 0 {
		return ""
	}
	// slice out "[name]" including the brackets
	nameWithBrackets := msg[i1+1 : i1+1+i2+1]
	// trim the brackets and return
	return strings.Trim(nameWithBrackets, "[]")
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
