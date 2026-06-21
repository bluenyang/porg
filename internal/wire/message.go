package wire

// MessageType PostgreSQL 프론트엔드/백엔드 메시지 타입 바이트
type MessageType byte

const (
	MsgQuery           = 'Q' // Simple Query
	MsgParse           = 'P' // Extended: Parse
	MsgBind            = 'B' // Extended: Bind
	MsgExecute         = 'E' // Extended: Execute
	MsgSync            = 'S' // Sync
	MsgTerminate       = 'X' // Terminate
	MsgDataRow         = 'D' // 결과 행
	MsgRowDesc         = 'T' // 컬럼 메타데이터
	MsgCommandComplete = 'C'
	MsgReadyForQuery   = 'Z'
	MsgErrorResponse   = 'E' // 서버→클라이언트
)
