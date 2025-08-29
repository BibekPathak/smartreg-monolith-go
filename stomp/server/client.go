package server

import "github.com/gorilla/websocket"

type Client struct {
	UserId string
	Conn   *websocket.Conn
}
