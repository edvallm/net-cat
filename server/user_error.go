package server

type userError struct {
	content string
	isError bool
}

type userNotification struct {
	content string
	isError bool
}

func (e userError) sendError(client *client) {
	client.conn.Write([]byte(e.content))
}

func (e userError) sendErrorln(client *client) {
	client.conn.Write([]byte(e.content+"\n"))
}

func (n userNotification) sendError(client *client) {
	client.conn.Write([]byte(n.content))
}

func (n userNotification) sendErrorln(client *client) {
	client.conn.Write([]byte(n.content+"\n"))
}

