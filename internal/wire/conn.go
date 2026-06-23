package wire

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strings"
)

const protocolVersion = 0x00030000 // 3.0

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

	// Read startup message from client
	params, err := c.readStartUp()
	if err != nil {
		fmt.Printf("readStartUp error: %v\n", err)
		return
	}
	fmt.Printf("client connected: user %s, database %s\n", params["user"], params["database"])

	//TODO: Check authentication and ready for query
}

func (c *Conn) readStartUp() (map[string]string, error) {
	// read whole length
	var length int32
	if err := binary.Read(c.conn, binary.BigEndian, &length); err != nil {
		return nil, fmt.Errorf("read length: %w", err)
	}

	// read left payload. (length included 4byte for itself)
	payload := make([]byte, length-4)
	if _, err := io.ReadFull(c.conn, payload); err != nil {
		return nil, fmt.Errorf("read payload: %w", err)
	}

	// Check protocol version
	version := binary.BigEndian.Uint32(payload[0:4])
	if version != protocolVersion {
		return nil, fmt.Errorf("invalid version: %d", version)
	}

	params := make(map[string]string)
	parts := strings.Split(string(payload[4:]), "\x00")
	for i := 0; i < len(parts)-1; i += 2 {
		key := parts[i]
		if key == "" {
			break
		}

		value := parts[i+1]
		params[key] = value
	}

	return params, nil
}
