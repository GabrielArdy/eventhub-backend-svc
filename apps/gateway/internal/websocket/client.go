package websocket

import (
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = pongWait * 9 / 10
	sendBufferSize = 16
)

// Client wraps one upgraded connection. This hub is push-only — the read
// pump exists solely to detect disconnect (a closed/erroring read) and to
// keep the pong deadline alive, not to accept inbound messages.
type Client struct {
	conn *websocket.Conn
	send chan []byte
	done chan struct{}
	once closeOnce
}

// closeOnce guards Close against being called from both the write pump
// (on a send error) and Hub.Broadcast (on a full buffer) concurrently.
type closeOnce struct {
	ch chan struct{}
}

func newClient(conn *websocket.Conn) *Client {
	return &Client{
		conn: conn,
		send: make(chan []byte, sendBufferSize),
		done: make(chan struct{}),
		once: closeOnce{ch: make(chan struct{})},
	}
}

func (c *Client) Close() {
	select {
	case <-c.once.ch:
		return // already closed
	default:
		close(c.once.ch)
		close(c.done)
		_ = c.conn.Close()
	}
}

// readPump drains and discards any inbound message — its only purpose is
// noticing when the connection dies (client navigated away, network
// drop). Runs until ReadMessage errors, then closes the connection.
func (c *Client) readPump() {
	defer c.Close()
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}

// writePump is the only goroutine allowed to call the gorilla connection's
// write methods (required by the library — concurrent writes are unsafe).
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Close()
	}()
	for {
		select {
		case payload, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, nil)
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-c.done:
			return
		}
	}
}
