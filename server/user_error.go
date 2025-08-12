package server

import "net"

type userError struct {
	content string
	isError bool
}

func (e userError) sendError(conn net.Conn) {
	conn.Write([]byte(e.content))
}

func (e userError) sendErrorln(conn net.Conn) {
	conn.Write([]byte(e.content+"\n"))
}

