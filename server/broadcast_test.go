package server

import "testing"

// It doesn't really test broadcastMessage function
func TestBroadcastMessage(t *testing.T) {
	tests := []struct {
		name    string
		message message
		want    string
		color   bool
	}{
		{
			name:    "Empty message",
			message: connectMessage{},
			want:    "[] [] has joined the chat.",
			color:   false,
		},
		{
			name: "Name change message",
			message: nameChangeMessage{
				oldName: "oldname",
				newName: "newname",
			},
			color: true,
			want:  colorCyan + "[] [oldname] changed their name to [newname]\x1b[0m",
		},
		{
			name: "Connect message",
			message: connectMessage{
				name: "Sample message",
			},
			color: true,
			want:  colorGreen + "[] [Sample message] has joined the chat.\x1b[0m",
		},
		{
			name: "User message",
			message: userMessage{
				group:      "groupname",
				content:    "Sample message",
				timestamp:  "2000-01-01 00:00:00",
				clientName: "name",
			},
			color: false,
			want:  "[2000-01-01 00:00:00][name]: Sample message",
		},
		{
			name: "User message with color",
			message: userMessage{
				group:       "groupname",
				content:     "Sample message",
				timestamp:   "2000-01-01 00:00:00",
				clientName:  "name",
				clientColor: colorBlue,
			},
			color: true,
			want:  "[2000-01-01 00:00:00][\033[34mname\033[0m]: Sample message",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.color {
				got := tt.message.getColored()
				if tt.want != got {
					t.Errorf("Expected %#v got %#v", tt.want, got)
				}
			} else {
				got := tt.message.getPlain()
				if tt.want != got {
					t.Errorf("Expected %#v got %#v", tt.want, got)
				}
			}
		})
	}
}
