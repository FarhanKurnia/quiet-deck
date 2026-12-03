package transport

import (
	"bytes"
	"net/http"
	"time"

	"digital-card-companion/server/internal/game"
	"digital-card-companion/server/internal/room"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const writeTimeout = 5 * time.Second

func (s *server) webSocket(c *gin.Context) {
	if c.GetHeader("Origin") != s.config.PublicOrigin {
		httpError(c, http.StatusForbidden, game.ErrUnauthorized)
		return
	}
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool {
		return r.Header.Get("Origin") == s.config.PublicOrigin
	}}
	socket, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer socket.Close()

	token, _ := c.Cookie(sessionCookie)
	session, err := s.manager.Connect(c.Param("code"), token)
	if err != nil {
		_ = writeMessage(socket, room.Message{Type: "session_error", Code: "UNAUTHORIZED"})
		writeClose(socket, "SESSION_EXPIRED")
		return
	}
	defer session.Disconnect()
	socket.SetReadLimit(maxMessage)
	_ = socket.SetReadDeadline(time.Now().Add(s.pongWait))
	socket.SetPongHandler(func(string) error {
		return socket.SetReadDeadline(time.Now().Add(s.pongWait))
	})
	go s.writeLoop(socket, session)
	for {
		messageType, body, err := socket.ReadMessage()
		if err != nil {
			return
		}
		var action room.Action
		if messageType != websocket.TextMessage || decode(bytes.NewReader(body), &action) != nil {
			// Invalid frames count against the same action limit.
			action = room.Action{}
		}
		session.Dispatch(action)
	}
}

func (s *server) writeLoop(socket *websocket.Conn, session *room.Connection) {
	defer socket.Close()
	ticker := time.NewTicker(s.pingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-session.Done():
			finishSocket(socket, session)
			return
		default:
		}
		select {
		case <-session.Done():
			finishSocket(socket, session)
			return
		case message, ok := <-session.Messages():
			if !ok {
				finishSocket(socket, session)
				return
			}
			if writeMessage(socket, message) != nil {
				return
			}
		case <-ticker.C:
			if socket.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeTimeout)) != nil {
				return
			}
		}
	}
}

func finishSocket(socket *websocket.Conn, session *room.Connection) {
	reason := session.CloseReason()
	if reason == "LEFT_ROOM" {
		// The leave receipt is queued immediately before the attachment closes.
		for message := range session.Messages() {
			if writeMessage(socket, message) != nil {
				return
			}
		}
	}
	writeClose(socket, reason)
}

func writeMessage(socket *websocket.Conn, message room.Message) error {
	if err := socket.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	return socket.WriteJSON(message)
}

func writeClose(socket *websocket.Conn, reason string) {
	code := websocket.CloseNormalClosure
	switch reason {
	case "SESSION_EXPIRED":
		code = 4001
	case "SESSION_REPLACED":
		code = 4002
	case "LEFT_ROOM":
		code = 4003
	case "SLOW_CLIENT":
		code = websocket.CloseTryAgainLater
	case "SERVER_RESTART":
		code = websocket.CloseServiceRestart
	}
	_ = socket.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(writeTimeout))
}
