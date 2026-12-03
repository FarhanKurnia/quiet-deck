package room

import (
	"crypto/sha256"
	"crypto/subtle"
	"slices"
	"strings"
	"sync"
	"time"

	"digital-card-companion/server/internal/game"
)

const (
	waiting      game.State = "WAITING"
	outboundSize            = 32
	dedupSize               = 128
	actionLimit             = 24
)

// Room serializes commands, connections, and timer callbacks with mu.
// Socket I/O runs outside the lock.
type Room struct {
	mu      sync.Mutex
	code    string
	config  Config
	remove  func(*Room)
	closed  bool
	members []*member
	hostID  string
	game    *game.Game
	version uint64

	idleTimer     *time.Timer
	idleDeadline  time.Time
	levelTimer    *time.Timer
	levelDeadline time.Time
	levelLeft     time.Duration
}

type member struct {
	id        string
	nickname  string
	tokenHash [sha256.Size]byte
	revoked   bool
	conn      *Connection
	grace     *time.Timer
	deadline  time.Time
	dedup     []receipt
	window    time.Time
	actions   int
}

// Connection is a unique attachment to a session. A replaced attachment can
// neither act nor disconnect its successor.
type Connection struct {
	room   *Room
	member *member
	out    chan Message
	done   chan struct{}
	reason string
}

func (c *Connection) Messages() <-chan Message { return c.out }
func (c *Connection) Done() <-chan struct{}    { return c.done }

// CloseReason is read after Done or Messages is closed.
func (c *Connection) CloseReason() string { return c.reason }

func (c *Connection) close(reason string) {
	c.reason = reason
	close(c.out)
	close(c.done)
}

func (c *Connection) Disconnect() {
	r := c.room
	r.mu.Lock()
	defer r.mu.Unlock()
	if c.member.conn == c {
		r.disconnect(c.member, "DISCONNECTED")
		r.changed()
	}
}

func newMember(nickname string) (*member, string, error) {
	id, err := randomID(12)
	if err != nil {
		return nil, "", err
	}
	token, err := randomID(32)
	if err != nil {
		return nil, "", err
	}
	return &member{id: id, nickname: nickname, tokenHash: sha256.Sum256([]byte(token))}, token, nil
}

func (r *Room) join(nickname string) (Membership, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed || !r.idleDeadline.IsZero() && !time.Now().Before(r.idleDeadline) {
		return Membership{}, ErrRoomNotFound
	}
	if r.game != nil {
		return Membership{}, ErrGameActive
	}
	if len(r.members) >= game.MaxPlayers {
		return Membership{}, ErrRoomFull
	}
	for _, p := range r.members {
		if strings.EqualFold(nickname, p.nickname) {
			return Membership{}, ErrNicknameTaken
		}
	}
	p, token, err := newMember(nickname)
	if err != nil {
		return Membership{}, err
	}
	r.members = append(r.members, p)
	r.startGrace(p)
	r.changed()
	return Membership{RoomCode: r.code, PlayerID: p.id, Token: token}, nil
}

func (r *Room) connect(tokenHash [sha256.Size]byte) (*Connection, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	if r.closed || !r.idleDeadline.IsZero() && !now.Before(r.idleDeadline) {
		return nil, game.ErrUnauthorized
	}
	for _, p := range r.members {
		if p.revoked || subtle.ConstantTimeCompare(p.tokenHash[:], tokenHash[:]) != 1 {
			continue
		}
		if !p.deadline.IsZero() && !now.Before(p.deadline) {
			r.removeMember(p, "SESSION_EXPIRED")
			r.changed()
			return nil, game.ErrUnauthorized
		}
		r.stopGrace(p)
		if p.conn != nil {
			p.conn.close("SESSION_REPLACED")
		}
		conn := &Connection{room: r, member: p, out: make(chan Message, outboundSize), done: make(chan struct{})}
		p.conn = conn
		r.assignHost()
		if r.state() == game.ConnectionPaused && r.allConnected() {
			_ = r.game.RestoreAfterReconnect()
			if r.state() == game.LevelClear {
				r.scheduleLevel(r.levelLeft)
			}
		}
		r.changed()
		return conn, nil
	}
	return nil, game.ErrUnauthorized
}

func (r *Room) disconnect(p *member, reason string) {
	p.conn.close(reason)
	p.conn = nil
	r.startGrace(p)
	if r.game == nil || r.game.PauseForDisconnect() != nil {
		return
	}
	if r.levelTimer != nil {
		r.levelLeft = max(0, time.Until(r.levelDeadline))
		r.stopLevel()
	}
}

func (r *Room) removeMember(p *member, reason string) {
	if p.conn != nil {
		p.conn.close(reason)
		p.conn = nil
	}
	r.stopGrace(p)
	p.revoked = true
	p.tokenHash = [sha256.Size]byte{}
	p.dedup = nil
	if r.game == nil {
		r.members = slices.DeleteFunc(r.members, func(candidate *member) bool { return p == candidate })
	} else if r.game.Abort() == nil {
		r.stopLevel()
	}
	r.assignHost()
}

func (r *Room) assignHost() {
	for _, p := range r.members {
		if p.id == r.hostID && !p.revoked {
			return
		}
	}
	r.hostID = ""
	for _, p := range r.members {
		if p.conn != nil {
			r.hostID = p.id
			return
		}
	}
}

func (r *Room) allConnected() bool {
	for _, p := range r.members {
		if p.conn == nil {
			return false
		}
	}
	return true
}

func (r *Room) state() game.State {
	if r.game == nil {
		return waiting
	}
	_, _, state := r.game.Position()
	return state
}

func isTerminal(state game.State) bool {
	return state == game.GameAborted || state == game.GameOver || state == game.Victory
}

func (r *Room) changed() {
	for {
		r.version++
		r.updateIdleTimer()
		slow := make([]*member, 0)
		for _, p := range r.members {
			if p.conn == nil {
				continue
			}
			snapshot := r.snapshot(p)
			select {
			case p.conn.out <- Message{Type: "snapshot", Snapshot: &snapshot}:
			default:
				slow = append(slow, p)
			}
		}
		if len(slow) == 0 {
			return
		}
		for _, p := range slow {
			r.disconnect(p, "SLOW_CLIENT")
		}
	}
}

func (r *Room) close(reason string) {
	if r.closed {
		return
	}
	r.closed = true
	r.stopLevel()
	if r.idleTimer != nil {
		r.idleTimer.Stop()
		r.idleTimer = nil
	}
	for _, p := range r.members {
		r.stopGrace(p)
		if p.conn != nil {
			p.conn.close(reason)
			p.conn = nil
		}
		p.dedup = nil
		p.tokenHash = [sha256.Size]byte{}
	}
	r.members, r.game = nil, nil
	r.remove(r)
}
