package wire

import (
	"net"
)

type Conn struct {
	conn net.Conn
}

// NewConn 새로운 연결 생성
func NewConn(conn net.Conn) *Conn {
	return &Conn{conn: conn}
}

// Handle Client의 연결 처리
func (c *Conn) Handle() {
	defer func(conn net.Conn) {
		err := conn.Close()
		if err != nil {

		}
	}(c.conn)
	// TODO: PostgreSQL startup message handling
}
