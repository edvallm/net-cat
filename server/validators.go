package server

import (
	"fmt"
	"errors"
)

// IsPortValid checks if the port is a valid number between 1-65535.
func isPortValid(port string) bool {
	var num uint16
	n, err := fmt.Sscanf(port, "%d", &num)
	if err != nil || n != 1 {
		return false
	}
	return num > 0
}

// Validate input against non printable ASCII characters and enforces maxMessageLength
func validateInput(s string) error {
	rs := []rune(s)
	if len(rs) > maxMessageLength {
		return fmt.Errorf("Message can't exceed %d characters.", maxMessageLength)
	}
	for _, r := range rs {
		if r < rune(32) || r == rune(127) {
			return errors.New("Non allowed characters detected. Message rejected.")
		}
	}
	return nil
}

func (s *server) validateName(name string) error {
	if name == "" {
		return errors.New("Empty names are not allowed.")
	}
	if len([]rune(name)) > maxNameLength {
		return fmt.Errorf("Names can have up to %d characters.", maxNameLength)
	}
	if s.isNameTaken(name) {
		return errors.New("This name is already taken.")
	}
	return nil
}

func validateGroupName(name string) error {
	if len([]rune(name)) > maxGroupLength {
		return fmt.Errorf("Group name can be up to %d characters.\n", maxGroupLength)
	}
	if name == "" {
		return errors.New("Group name cannot be empty.\n")
	}
	return nil
}
