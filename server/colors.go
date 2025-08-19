package server

import "fmt"

const (
	// ANSI codes
	ansiReset    = "\033[0m"
	ansiBold     = "\033[1m"
	colorRed     = "\033[31m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorBlue    = "\033[34m"
	colorMagenta = "\033[35m"
	colorCyan    = "\033[36m"
	clearScreen  = "\033[3J\033[H\033[2J"
)

var usableANSIColors = []int{
	30, 31, 32, 33, 34, 35, 36, 37, 38, 39,
	40, 41, 42, 43, 44, 45, 46, 47, 48, 49,
	50, 51, 64, 65, 66, 67, 68, 69, 70, 71,
	72, 73, 74, 75, 76, 77, 78, 79, 80, 81,
	82, 83, 84, 85, 86, 87, 100, 101, 102, 103,
	104, 105, 106, 107, 108, 109, 110, 111, 112, 113,
	114, 115, 116, 117, 118, 119, 120, 121, 122, 123,
	133, 134, 135, 136, 137, 138, 139, 140, 141, 142,
	143, 144, 145, 146, 147, 148, 149, 150, 151, 152,
	153, 154, 155, 156, 157, 158, 167, 168, 169, 170,
	171, 172, 173, 174, 175, 176, 177, 178, 179, 180,
	181, 182, 183, 184, 185, 186, 187, 188, 189, 190,
	191, 202, 203, 204, 205, 206, 207, 208, 209, 210,
	211, 212, 213, 214, 215, 216, 217, 218, 219, 220,
	221, 222, 223, 224, 225,
}

func (s *server) nextANSIColor() string {
	n := s.getColorSeqAndIncrement()

	idx := (n * 67) % len(usableANSIColors)
	code := usableANSIColors[idx]
	return fmt.Sprintf("\033[38;5;%dm", code)
}

func (s *server) getColorSeqAndIncrement() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.colorSeq
	s.colorSeq++
	return n
}
