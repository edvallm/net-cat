package server

import (
	"fmt"
	"os"
	"time"
)

func appendToLog(msg message) {
	date := time.Now().Format("2006-01-02") // e.g., 2025-07-28
	dir := fmt.Sprintf("chatlog/%s", msg.getGroupName())
	filename := fmt.Sprintf("%s/%s.log", dir, date)

	// Create directory if not exists
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		fmt.Println("error creating log directory:", err)
		return
	}

	// Open file for append
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("error writing to log file:", err)
		return
	}
	defer f.Close()

	_, _ = f.WriteString(msg.getPlain() + "\n")
}

func (s *server) appendHistory(msg message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.groups[msg.getGroupName()]
	if !ok {
		printInfo(fmt.Sprintf("Target group [%s] was not found", msg.getGroupName()))
		return
	}
	s.groups[msg.getGroupName()].history = append(s.groups[msg.getGroupName()].history, msg)
}
