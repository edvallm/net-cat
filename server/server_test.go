package server

import (
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct{
		name string
		args []string
		expected_port string
		expected_clients int
		expected_color bool
		want_error bool
		want_error_message string
	}{
		{
			name: "No args",
			args: []string{},
			expected_port: defaultPort,
			expected_clients: defaultMaxClients,
			expected_color: false,
			want_error: false,
		},
		{
			name: "Port given",
			args: []string{"1523"},
			expected_port: "1523",
			expected_clients: defaultMaxClients,
			expected_color: false,
			want_error: false,
		},
		{
			name: "Wrong port given",
			args: []string{"621541"},
			expected_port: "",
			expected_clients: defaultMaxClients,
			expected_color: false,
			want_error: true,
		},
		{
			name: "Max clients given short flag",
			args: []string{"-m", "15"},
			expected_port: "8989",
			expected_clients: 15,
			expected_color: false,
			want_error: false,
		},
		{
			name: "Max clients given long flag",
			args: []string{"--maxclients", "15"},
			expected_port: defaultPort,
			expected_clients: 15,
			expected_color: false,
			want_error: false,
		},
		{
			name: "Wrong max clients given short flag",
			args: []string{"-m", "--pnv0v3ym1-ymvy--1t0"},
			expected_port: "8989",
			expected_clients: 15,
			expected_color: false,
			want_error: true,
		},
		{
			name: "Max clients flags with no value",
			args: []string{"-m"},
			expected_port: "8989",
			expected_clients: 15,
			expected_color: false,
			want_error: true,
		},
		{
			name: "Color flag short flag",
			args: []string{"-c"},
			expected_port: defaultPort,
			expected_clients: defaultMaxClients,
			expected_color: true,
			want_error: false,
		},
		{
			name: "Color flag long flag",
			args: []string{"--color"},
			expected_port: defaultPort,
			expected_clients: defaultMaxClients,
			expected_color: true,
			want_error: false,
		},
		{
			name: "Non existing flag",
			args: []string{"-t"},
			expected_port: "8989",
			expected_clients: 15,
			expected_color: false,
			want_error: true,
		},
		{
			name: "Unexpected argument flag",
			args: []string{"15154", "unexpected_arg"},
			expected_port: "8989",
			expected_clients: 15,
			expected_color: false,
			want_error: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := ParseArgs(tt.args ...)
			if tt.want_error {
				if err == nil {
					t.Errorf("Error was expected, got %v",err)
				}
			} else {
				if res.port != tt.expected_port {
					t.Errorf("Expected port %v, got %v", tt.expected_port, res.port)
				}
				if res.maxClients != tt.expected_clients {
					t.Errorf("Expected max clients %v, got %v", tt.expected_clients, res.maxClients)
				}
				if res.color != tt.expected_color {
					t.Errorf("Expected color %v, got %v", tt.expected_color, res.color)
				}
			}
		})
	}
}
