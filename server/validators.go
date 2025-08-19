package server

import (
	"fmt"
)

// isValidNonNegativeNumber checks if the string only contains decimal digits.
func isValidNonNegativeNumber(num string) bool {
	for _, r := range num {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// IsPortValid checks if the port is a valid number between 1-65535.
func isPortValid(port string) bool {
	if len(port) > 5 {
		return false
	}
	if !isValidNonNegativeNumber(port) {
		return false
	}
	var num uint16
	n, err := fmt.Sscanf(port, "%d", &num)
	if err != nil || n != 1 {
		return false
	}
	return num > 0
}

// Validate input against non printable ASCII characters and enforces maxMessageLength
func validateInput(s string) userError {
	rs := []rune(s)
	if len(rs) > maxMessageLength {
		return userError{
			content: fmt.Sprintf("Message can't exceed %d characters.", maxMessageLength),
			isError: true,
		}
	}
	for _, r := range rs {
		if r < rune(32) || r == rune(127) {
			return userError{
				content: "Non allowed characters detected. Message rejected.",
				isError: true,
			}
		}
	}
	return userError{isError: false}
}

func (s *server) validateName(name string) userError {
	if name == "" {
		return userError{
			content: "Empty names are not allowed.",
			isError: true,
		}
	}
	if len([]rune(name)) > maxNameLength {
		return userError{
			content: fmt.Sprintf("Names can have up to %d characters.", maxNameLength),
			isError: true,
		}
	}
	if s.isNameTaken(name) {
		return userError{
			content: "This name is already taken.",
			isError: true,
		}
	}
	return userError{isError: false}
}

func validateGroupName(name string) userError {
	if len([]rune(name)) > maxGroupLength {
		return userError{
			content: fmt.Sprintf("Group name can be up to %d characters.", maxGroupLength),
			isError: true,
		}
	}
	if name == "" {
		return userError{
			content: "Group name cannot be empty.",
			isError: true,
		}
	}
	return userError{isError: false}
}
