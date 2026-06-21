package wire

import (
	"fmt"
	"net"
)

type Server struct {
	// 예를 들어 ":5432"
	addr string
}

// NewServer 새로운 서버 생성
func NewServer(addr string) *Server {
	return &Server{addr: addr}
}

// Listen 서버를 시작하고 클라이언트와 연결
func (s *Server) Listen() error {
	// tcp 포트에서 리스닝
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	// 서버 종료 시 리스너 닫기
	defer func(listener net.Listener) {
		err := listener.Close()
		if err != nil {

		}
	}(listener)

	// 클라이언트의 연결을 수락하고 처리
	for {
		conn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("accept: %w", err)
		}
		go NewConn(conn).Handle()
	}
}
