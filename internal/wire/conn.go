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

// Handle = 연결 1개의 수명주기.
// 순서:
//  1. StartupMessage 수신 (타입 바이트 없음)
//  2. AuthenticationOk 송신
//  3. (선택) ParameterStatus, BackendKeyData
//  4. ReadyForQuery 송신
//  5. 이후 type+length 프레임 루프 (Query 'Q' 등)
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

	// TODO(handshake):
	//  1. write AuthenticationOk  ('R', length=8, 0)
	//  2. write ParameterStatus   ('S', ...)  // 최소 server_version, client_encoding
	//  3. write ReadyForQuery     ('Z', 'I')

	// AuthOK: Int32(0)
	// 성공하면 'R' | 0 0 0 8 | 0 0 0 0
	buf := make([]byte, 4)
	if err := c.writeMessage(byte(MsgAuthRequest), buf); err != nil {
		fmt.Printf("writeMessage error: %v\n", err)
		return
	}
	// 준비되면 'Z' | 0 0 0 5 | 'I'
	if err := c.writeMessage(byte(MsgReadyForQuery), []byte{'I'}); err != nil {
		fmt.Printf("writeMessage error: %v\n", err)
		return
	}

	// 그 다음 Simple Query 루프에서 MsgQuery 처리
}

// length = 자기 4바이트 + version(4) + "key\0value\0...\0\0"
// payload 크기는 항상 length-4. type 바이트가 없으므로
// 일반 메시지 리더와 분리해야 한다.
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
	// 0x00030000 = Protocol 3.0 (현재 사실상 표준)
	// 이 자리에 SSLRequest(80877103) / CancelRequest(80877102)가
	// 올 수 있다. 지금은 미지원 → 나중에 version 분기 필요.
	version := binary.BigEndian.Uint32(payload[0:4])
	if version != protocolVersion {
		return nil, fmt.Errorf("invalid version: %d", version)
	}

	params := make(map[string]string)
	parts := strings.Split(string(payload[4:]), "\x00")
	// Startup parameter: (key\0 value\0)* \0
	// 흔한 키: user, database, client_encoding, application_name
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

func (c *Conn) writeMessage(typ byte, payload []byte) error {
	// length = 4(자기 4바이트) + payload 길이
	length := int32(4 + len(payload))
	if err := binary.Write(c.conn, binary.BigEndian, typ); err != nil {
		return fmt.Errorf("write typ: %w", err)
	}
	if err := binary.Write(c.conn, binary.BigEndian, length); err != nil {
		return fmt.Errorf("write length: %w", err)
	}
	_, err := c.conn.Write(payload)
	return err
}
