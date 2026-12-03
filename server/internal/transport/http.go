package transport

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"digital-card-companion/server/internal/game"
	"digital-card-companion/server/internal/room"
	"github.com/gin-gonic/gin"
)

const (
	sessionCookie = "room_session"
	maxMessage    = 2048
)

type Config struct {
	PublicOrigin string
	Production   bool
	StaticDir    string
}

type server struct {
	manager    *room.Manager
	config     Config
	lobbyLimit lobbyLimiter
	pingEvery  time.Duration
	pongWait   time.Duration
}

func New(manager *room.Manager, config Config) (http.Handler, error) {
	origin, err := url.Parse(config.PublicOrigin)
	if err != nil || (origin.Scheme != "http" && origin.Scheme != "https") || origin.Hostname() == "" ||
		origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" ||
		origin.Scheme+"://"+origin.Host != config.PublicOrigin || (config.Production && origin.Scheme != "https") {
		return nil, errors.New("PUBLIC_ORIGIN must be a complete origin without a trailing slash, and use HTTPS in production")
	}
	if config.StaticDir != "" {
		if err := validateStaticDir(config.StaticDir); err != nil {
			return nil, err
		}
	}
	s := &server{manager: manager, config: config, pingEvery: 20 * time.Second, pongWait: 45 * time.Second}
	return s.routes(), nil
}

func (s *server) routes() http.Handler {
	router := gin.New()
	// A recovery trace may include request headers. Keep tokens out of logs.
	router.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ any) {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL_ERROR"})
	}))
	router.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	router.POST("/api/rooms", s.create)
	router.POST("/api/rooms/:code/join", s.join)
	router.GET("/ws/:code", s.webSocket)
	if s.config.StaticDir != "" {
		serveFrontend(router, s.config.StaticDir)
	}
	return router
}

func (s *server) create(c *gin.Context) {
	var request struct {
		Nickname string `json:"nickname"`
	}
	if !s.readLobbyRequest(c, &request) {
		return
	}
	membership, err := s.manager.Create(request.Nickname)
	s.respondMembership(c, membership, err, http.StatusCreated)
}

func (s *server) join(c *gin.Context) {
	var request struct {
		Nickname string `json:"nickname"`
	}
	if !s.readLobbyRequest(c, &request) {
		return
	}
	membership, err := s.manager.Join(c.Param("code"), request.Nickname)
	s.respondMembership(c, membership, err, http.StatusOK)
}

func (s *server) readLobbyRequest(c *gin.Context, dst any) bool {
	if origin := c.GetHeader("Origin"); origin != "" && origin != s.config.PublicOrigin {
		httpError(c, http.StatusForbidden, game.ErrUnauthorized)
		return false
	}
	// Do not use untrusted forwarded headers as rate-limit identities.
	ip, _, _ := net.SplitHostPort(c.Request.RemoteAddr)
	if !s.lobbyLimit.allow(ip) {
		httpError(c, http.StatusTooManyRequests, room.ErrRateLimited)
		return false
	}
	contentType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	body := http.MaxBytesReader(c.Writer, c.Request.Body, maxMessage)
	defer body.Close()
	if err != nil || contentType != "application/json" || decode(body, dst) != nil {
		httpError(c, http.StatusBadRequest, game.ErrInvalidInput)
		return false
	}
	return true
}

func (s *server) respondMembership(c *gin.Context, membership room.Membership, err error, successStatus int) {
	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, game.ErrInvalidInput):
			status = http.StatusBadRequest
		case errors.Is(err, room.ErrRoomNotFound):
			status = http.StatusNotFound
		case errors.Is(err, room.ErrRoomFull), errors.Is(err, room.ErrGameActive), errors.Is(err, room.ErrNicknameTaken):
			status = http.StatusConflict
		}
		httpError(c, status, err)
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name: sessionCookie, Value: membership.Token, Path: "/ws/" + membership.RoomCode,
		HttpOnly: true, Secure: s.config.Production, SameSite: http.SameSiteStrictMode,
	})
	c.Header("Cache-Control", "no-store")
	c.JSON(successStatus, membership)
}

func httpError(c *gin.Context, status int, err error) {
	c.Header("Cache-Control", "no-store")
	c.JSON(status, gin.H{"code": room.ErrorCode(err)})
}

func decode(r io.Reader, dst any) error {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if decoder.Decode(new(json.RawMessage)) != io.EOF {
		return errors.New("expected one JSON value")
	}
	return nil
}

type lobbyLimiter struct {
	mu      sync.Mutex
	resetAt time.Time
	hits    map[string]int
}

func (l *lobbyLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if !now.Before(l.resetAt) {
		l.hits = make(map[string]int)
		l.resetAt = now.Add(time.Minute)
	}
	hits, exists := l.hits[ip]
	if hits >= 180 || (!exists && len(l.hits) >= 4096) {
		return false
	}
	l.hits[ip] = hits + 1
	return true
}
