package frame

import "fmt"

type HeaderKey string

const (
	HDR_CONTENT_LENGTH HeaderKey = "content-length"
	HDR_CONTENT_TYPE   HeaderKey = "content-type"
	HDR_RECEIPT        HeaderKey = "receipt"
	HDR_ACCEPT_VERSION HeaderKey = "accept-version"
	HDR_HOST           HeaderKey = "host"
	HDR_VERSION        HeaderKey = "version"
	HDR_LOGIN          HeaderKey = "login"
	HDR_PASSCODE       HeaderKey = "passcode"
	HDR_HEARTBEAT      HeaderKey = "heart-beat"
	HDR_SESSION        HeaderKey = "session"
	HDR_SERVER         HeaderKey = "server"
	HDR_DESTINATION    HeaderKey = "destination"
	HDR_ID             HeaderKey = "id"
	HDR_ACK            HeaderKey = "ack"
	HDR_TRANSACTION    HeaderKey = "transaction"
	HDR_RECEIPT_ID     HeaderKey = "receipt-id"
	HDR_SUBSCRIPTION   HeaderKey = "subscription"
	HDR_MESSAGE_ID     HeaderKey = "message-id"
	HDR_MESSAGE        HeaderKey = "message"
)

type Headers map[HeaderKey]string

func NewHeaders(headers ...string) Headers {
	h := make(Headers)

	for i := 0; i < len(headers); i += 2 {
		h.Put(HeaderKey(headers[i]), headers[i+1])
	}

	return h
}

func (h Headers) Put(key HeaderKey, value string) {
	h[key] = value
}

func (h Headers) Contains(key HeaderKey) bool {
	_, ok := h[key]
	return ok
}

func (h Headers) Get(key HeaderKey) (string, error) {
	if val, ok := h[key]; ok {
		return val, nil
	}
	return "", fmt.Errorf("header not found")
}
