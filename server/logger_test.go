package server

import (
	"os"
	"testing"
	"time"
)

func TestAppendToLog(t *testing.T) {
	tests := []struct {
		name  string
		msg   message
		want  string
	}{
		{
			name: "Generic test",
			msg: userMessage{
				group:      "test01",
				content:    "Sample message",
				timestamp:  "2000-01-01 00:00:00",
				clientName: "name",
			},
			want: "[2000-01-01 00:00:00][name]: Sample message\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appendToLog(tt.msg)
			got, err := os.ReadFile("chatlog/" + tt.msg.getGroupName() + "/" + time.Now().Format("2006-01-02") + ".log")
			if err != nil {
				t.Fatalf("Error: %v", err.Error())
			}
			if string(got) != tt.want {
				t.Errorf(`Expected "%v" got "%v"`, tt.want, string(got))
			}
			err = os.RemoveAll("chatlog")
			if err != nil {
				t.Fatalf("Error: %v", err.Error())
			}
		})
	}
}
