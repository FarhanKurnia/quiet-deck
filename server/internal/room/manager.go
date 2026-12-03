package room

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"digital-card-companion/server/internal/game"
)

var (
	ErrRoomNotFound       = errors.New("ROOM_NOT_FOUND")
	ErrRoomFull           = errors.New("ROOM_FULL")
	ErrGameActive         = errors.New("GAME_ACTIVE")
	ErrNicknameTaken      = errors.New("NICKNAME_TAKEN")
	ErrPlayerDisconnected = errors.New("PLAYER_DISCONNECTED")
	ErrRateLimited        = errors.New("RATE_LIMITED")
)

const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func ValidCode(code string) bool {
	return len(code) == 6 && !strings.ContainsFunc(code, func(ch rune) bool {
		return !strings.ContainsRune(alphabet, ch)
	})
}

type Config struct {
	ReconnectGrace time.Duration
	IdleTTL        time.Duration
	LevelSummary   time.Duration
}

type Membership struct {
	RoomCode string `json:"roomCode"`
	PlayerID string `json:"playerId"`
	Token    string `json:"-"`
}

type Manager struct {
	mu     sync.RWMutex
	rooms  map[string]*Room
	config Config
	closed bool
}

func NewManager(config Config) *Manager {
	if config.ReconnectGrace <= 0 {
		config.ReconnectGrace = time.Minute
	}
	if config.IdleTTL <= 0 {
		config.IdleTTL = 30 * time.Minute
	}
	if config.LevelSummary <= 0 {
		config.LevelSummary = 1500 * time.Millisecond
	}
	return &Manager{rooms: make(map[string]*Room), config: config}
}

func (m *Manager) Create(nickname string) (Membership, error) {
	nickname, err := validateNickname(nickname)
	if err != nil {
		return Membership{}, game.ErrInvalidInput
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return Membership{}, ErrRoomNotFound
	}
	for {
		code, err := randomCode()
		if err != nil {
			return Membership{}, err
		}
		if m.rooms[code] != nil {
			continue
		}
		r := &Room{code: code, config: m.config, remove: m.remove}
		p, token, err := newMember(nickname)
		if err != nil {
			return Membership{}, err
		}
		r.members = []*member{p}
		r.hostID = p.id
		r.mu.Lock()
		m.rooms[code] = r
		r.startGrace(p)
		r.changed()
		r.mu.Unlock()
		return Membership{RoomCode: code, PlayerID: p.id, Token: token}, nil
	}
}

func (m *Manager) Join(code, nickname string) (Membership, error) {
	nickname, err := validateNickname(nickname)
	if err != nil {
		return Membership{}, err
	}
	r := m.lookup(code)
	if r == nil {
		return Membership{}, ErrRoomNotFound
	}
	return r.join(nickname)
}

func (m *Manager) Connect(code, token string) (*Connection, error) {
	r := m.lookup(code)
	if r == nil || token == "" {
		return nil, game.ErrUnauthorized
	}
	return r.connect(sha256.Sum256([]byte(token)))
}

func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	rooms := m.rooms
	m.rooms = nil
	m.mu.Unlock()
	for _, r := range rooms {
		r.mu.Lock()
		r.close("SERVER_RESTART")
		r.mu.Unlock()
	}
}

func (m *Manager) lookup(code string) *Room {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.rooms[strings.ToUpper(strings.TrimSpace(code))]
}

func (m *Manager) remove(r *Room) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rooms[r.code] == r {
		delete(m.rooms, r.code)
	}
}

func validateNickname(nickname string) (string, error) {
	nickname = strings.TrimSpace(nickname)
	length := utf8.RuneCountInString(nickname)
	if !utf8.ValidString(nickname) || length < 2 || length > 20 || strings.ContainsFunc(nickname, unicode.IsControl) {
		return "", game.ErrInvalidInput
	}
	return nickname, nil
}

func randomCode() (string, error) {
	var code [6]byte
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		code[i] = alphabet[n.Int64()]
	}
	return string(code[:]), nil
}

func randomID(size int) (string, error) {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
