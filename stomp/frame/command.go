package frame

type CommandType string

const (
	CMD_CONNECT   CommandType = "CONNECT"
	CMD_CONNECTED CommandType = "CONNECTED"
	CMD_STOMP     CommandType = "STOMP"

	// Client commands
	CMD_SEND        = "SEND"
	CMD_SUBSCRIBE   = "SUBSCRIBE"
	CMD_UNSUBSCRIBE = "UNSUBSCRIBE"
	CMD_ACK         = "ACK"
	CMD_NACK        = "NACK"
	CMD_BEGIN       = "BEGIN"
	CMD_COMMIT      = "COMMIT"
	CMD_ABORT       = "ABORT"
	CMD_DISCONNECT  = "DISCONNECT"

	// Server commands
	CMD_MESSAGE = "MESSAGE"
	CMD_RECEIPT = "RECEIPT"
	CMD_ERROR   = "ERROR"
)
