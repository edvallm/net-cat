package server

import "testing"

func TestIsPortValid(t *testing.T) {
	tests := []struct {
		name string
		port string
		want bool
	}{
		{
			name: "Valid",
			port: "2525",
			want: true,
		},
		{
			name: "Invalid",
			port: "252525",
			want: false,
		},
		{
			name: "Invalid with chars",
			port: "aaa",
			want: false,
		},
		{
			name: "Negative",
			port: "-2525",
			want: false,
		},
		{
			name: "Zero",
			port: "0",
			want: false,
		},
		{
			name: "One",
			port: "1",
			want: true,
		},
		{
			name: "Empty",
			port: "",
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isPortValid(tt.port)
			if tt.want != got {
				t.Errorf("Expected %t got %t", tt.want, got)
			}
		})
	}
}

// func TestNewSystemMessage(t *testing.T) {
// 	tests := []struct {
// 		name    string
// 		group   string
// 		content string
// 		want    broadcastMessage
// 	}{
// 		{
// 			name: "Empty",
// 			want: broadcastMessage{
// 				messageType: "system",
// 			},
// 		},
// 		{
// 			name:  "Empty with group set",
// 			group: "test",
// 			want: broadcastMessage{
// 				group:       "test",
// 				messageType: "system",
// 			},
// 		},
// 		{
// 			name:    "Empty with content set",
// 			content: "Sample message",
// 			want: broadcastMessage{
// 				content:     "Sample message",
// 				messageType: "system",
// 			},
// 		},
// 		{
// 			name:    "With values",
// 			group:   "test",
// 			content: "Sample message",
// 			want: broadcastMessage{
// 				group:       "test",
// 				content:     "Sample message",
// 				messageType: "system",
// 			},
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got := newSystemMessage(tt.group, tt.content)
// 			if tt.want != got {
// 				t.Errorf("Expected %v got %v", tt.want, got)
// 			}
// 		})
// 	}
// }
//
// func TestNewUserMessage(t *testing.T) {
// 	tests := []struct {
// 		name    string
// 		group   string
// 		content string
// 		color   string
// 		want    broadcastMessage
// 	}{
// 		{
// 			name: "Empty",
// 			want: broadcastMessage{
// 				messageType: "user",
// 			},
// 		},
// 		{
// 			name:  "Empty with group set",
// 			group: "test",
// 			want: broadcastMessage{
// 				group:       "test",
// 				messageType: "user",
// 			},
// 		},
// 		{
// 			name:    "Empty with content set",
// 			content: "Sample message",
// 			want: broadcastMessage{
// 				content:     "Sample message",
// 				messageType: "user",
// 			},
// 		},
// 		{
// 			name:    "With values",
// 			group:   "test",
// 			content: "Sample message",
// 			want: broadcastMessage{
// 				group:       "test",
// 				content:     "Sample message",
// 				messageType: "user",
// 			},
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got := newUserMessage(tt.group, tt.content, tt.color)
// 			if tt.want != got {
// 				t.Errorf("Expected %v got %v", tt.want, got)
// 			}
// 		})
// 	}
// }
//
// func TestNewChangeNameMessage(t *testing.T) {
// 	tests := []struct {
// 		name    string
// 		group   string
// 		content string
// 		want    broadcastMessage
// 	}{
// 		{
// 			name: "Empty",
// 			want: broadcastMessage{
// 				messageType: "namechange",
// 			},
// 		},
// 		{
// 			name:  "Empty with group set",
// 			group: "test",
// 			want: broadcastMessage{
// 				group:       "test",
// 				messageType: "namechange",
// 			},
// 		},
// 		{
// 			name:    "Empty with content set",
// 			content: "Sample message",
// 			want: broadcastMessage{
// 				content:     "Sample message",
// 				messageType: "namechange",
// 			},
// 		},
// 		{
// 			name:    "With values",
// 			group:   "test",
// 			content: "Sample message",
// 			want: broadcastMessage{
// 				group:       "test",
// 				content:     "Sample message",
// 				messageType: "namechange",
// 			},
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got := newNameChangeMessage(tt.group, tt.content)
// 			if tt.want != got {
// 				t.Errorf("Expected %v got %v", tt.want, got)
// 			}
// 		})
// 	}
// }
