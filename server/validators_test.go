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

func TestValidateInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  userError
	}{
		{
			name:  "Valid",
			input: "valid",
			want: userError{
				isError: false,
			},
		},
		{
			name:  "Invalid characters (\x00)",
			input: "valid" + string('\x00'),
			want: userError{
				isError: true,
				content: "Non allowed characters detected. Message rejected.",
			},
		},
		{
			name:  "Invalid characters (\x1f)",
			input: "valid" + string('\x1f'),
			want: userError{
				isError: true,
				content: "Non allowed characters detected. Message rejected.",
			},
		},
		{
			name:  "Invalid characters (\x7f)",
			input: "valid" + string('\x7f'),
			want: userError{
				isError: true,
				content: "Non allowed characters detected. Message rejected.",
			},
		},
		{
			name:  "Full length message (1024 characters)",
			input: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			want: userError{
				isError: false,
			},
		},
		{
			name:  "Exceeding max length message (1025 characters)",
			input: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			want: userError{
				isError: true,
				content: "Message can't exceed 1024 characters.",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateInput(tt.input)
			if got != tt.want {
				t.Errorf("Expected %#v got %#v", tt.want, got)
			}
		})
	}
}

// func (s *server) validateName(name string) userError {
func TestValidateGroupName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  userError
	}{
		{
			name:  "Empty",
			input: "",
			want: userError{
				isError: true,
				content: "Group name cannot be empty.",
			},
		},
		{
			name:  "Valid",
			input: "valid",
			want: userError{
				isError: false,
			},
		},
		{
			name:  "Full length group name (25 characters)",
			input: "aaaaaaaaaaaaaaaaaaaaaaaaa",
			want: userError{
				isError: false,
			},
		},
		{
			name:  "Too many (26) characters",
			input: "aaaaaaaaaaaaaaaaaaaaaaaaaa",
			want: userError{
				isError: true,
				content: "Group name can be up to 25 characters.",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validateGroupName(tt.input)
			if got != tt.want {
				t.Errorf("Expected %#v got %#v", tt.want, got)
			}
		})
	}
}
