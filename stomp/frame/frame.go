package frame

type Frame struct {
	Command CommandType
	Headers Headers
	Body    []byte
}

func NewConnectedFrame(headers ...string) *Frame {
	h := NewHeaders(headers...)
	h.Put(HDR_ACCEPT_VERSION, "1.1")

	f := &Frame{
		Command: CMD_CONNECTED,
		Headers: h, // TODO: Add support for other versions
		Body:    []byte{0},
	}

	return f
}

func NewErrorFramePlainText(reason []byte, headers ...string) *Frame {
	h := NewHeaders(headers...)
	h.Put(HDR_CONTENT_TYPE, "text/plain")

	f := &Frame{
		Command: CMD_ERROR,
		Headers: h,
		Body:    reason,
	}

	return f
}
