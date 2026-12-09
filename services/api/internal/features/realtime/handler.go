package realtime

import (
	"context"
	"errors"
	"net/http"
	"time"

	"example.com/api/internal/platform/authtoken"
	"example.com/api/internal/platform/logger"
	"example.com/api/internal/platform/middleware"
	platformrealtime "example.com/api/internal/platform/realtime"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"
)

const (
	authTimeout  = 10 * time.Second
	writeTimeout = 10 * time.Second
	pingInterval = 25 * time.Second

	// Application close codes (4000-4999 are reserved for applications).
	closeUnauthorized = websocket.StatusCode(4401)
	closeTokenExpired = websocket.StatusCode(4001)
)

type Handler struct {
	hub           *platformrealtime.Hub
	jwtSecret     []byte
	sessionActive middleware.SessionValidator
}

func NewHandler(hub *platformrealtime.Hub, jwtSecret []byte, sessionActive middleware.SessionValidator) *Handler {
	return &Handler{hub: hub, jwtSecret: jwtSecret, sessionActive: sessionActive}
}

// Connect upgrades to a WebSocket, authenticates with the first frame and
// then streams the user's events until the access token expires; clients
// reconnect with a fresh token.
func (h *Handler) Connect(c *gin.Context) {
	// Origin checks protect cookie-authenticated sockets from cross-site
	// hijacking. This socket carries no ambient credentials (the token is
	// sent explicitly in the first frame), and native apps send no Origin.
	conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		logger.LogHandlerError(c, "realtime.accept", http.StatusBadRequest, err)
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(8 << 10)

	ctx := c.Request.Context()
	claims, err := h.authenticate(ctx, conn)
	if err != nil {
		_ = conn.Close(closeUnauthorized, "unauthorized")
		return
	}

	client := h.hub.Register(claims.UserID)
	defer h.hub.Unregister(client)

	if err := writeJSON(ctx, conn, controlMessage{Type: "ready"}); err != nil {
		return
	}

	// The client never needs to send data after authentication; CloseRead
	// handles control frames and cancels ctx when the peer goes away.
	ctx = conn.CloseRead(ctx)

	expiry := time.NewTimer(time.Until(claims.ExpiresAt.Time))
	defer expiry.Stop()
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-expiry.C:
			_ = conn.Close(closeTokenExpired, "token expired")
			return
		case <-ping.C:
			pingCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Ping(pingCtx)
			cancel()
			if err != nil {
				return
			}
		case payload, ok := <-client.Messages():
			if !ok {
				_ = conn.Close(websocket.StatusTryAgainLater, "resync required")
				return
			}
			writeCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Write(writeCtx, websocket.MessageText, payload)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

func (h *Handler) authenticate(ctx context.Context, conn *websocket.Conn) (authtoken.Claims, error) {
	authCtx, cancel := context.WithTimeout(ctx, authTimeout)
	defer cancel()
	var msg authMessage
	if err := wsjson.Read(authCtx, conn, &msg); err != nil {
		return authtoken.Claims{}, err
	}
	if msg.Type != "auth" {
		return authtoken.Claims{}, errors.New("expected auth message")
	}
	claims, err := authtoken.Verify(h.jwtSecret, msg.Token)
	if err != nil {
		return authtoken.Claims{}, err
	}
	active, err := h.sessionActive(ctx, claims.UserID, claims.SessionID)
	if err != nil || !active {
		return authtoken.Claims{}, errors.New("session revoked")
	}
	return claims, nil
}

func writeJSON(ctx context.Context, conn *websocket.Conn, v any) error {
	writeCtx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return wsjson.Write(writeCtx, conn, v)
}
