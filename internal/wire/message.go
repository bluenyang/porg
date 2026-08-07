package wire

// PostgreSQL FE/BE Protocol message type Character
//
// NOTE:
// Common Message Frame:
//   Byte1  type
//   Int32  length (Included itself, excluded type)
//   Bytes  payload
//
// Exception: Startup / SSLRequest / CancelRequest hasn't the type byte,
// only the length and payload (ref. conn.readStartUp)
//
// Spec: https://www.postgresql.org/docs/current/protocol-message-formats.html

// FrontendMessageType 클라이언트 → 서버
type FrontendMessageType byte

const (
	MsgQuery     FrontendMessageType = 'Q' // Simple Query
	MsgParse     FrontendMessageType = 'P' // Extended: Parse
	MsgBind      FrontendMessageType = 'B' // Extended: Bind
	MsgExecute   FrontendMessageType = 'E' // Extended: Execute
	MsgSync      FrontendMessageType = 'S' // Sync
	MsgTerminate FrontendMessageType = 'X' // Terminate
)

// BackendMessageType 서버 → 클라이언트
type BackendMessageType byte

const (
	MsgDataRow         BackendMessageType = 'D'
	MsgRowDescription  BackendMessageType = 'T'
	MsgCommandComplete BackendMessageType = 'C'
	MsgReadyForQuery   BackendMessageType = 'Z' // payload: 트랜잭션 상태 1바이트 'I'/'T'/'E'
	MsgErrorResponse   BackendMessageType = 'E'
	MsgAuthRequest     BackendMessageType = 'R' // Authentication*; AuthOk는 payload Int32 == 0
)

// MEMO: 곧 필요해질 예정
// ParameterStatus 'S'
// BackendKeyData  'K'
