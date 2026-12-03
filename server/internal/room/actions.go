package room

import (
	"errors"
	"slices"
	"time"

	"digital-card-companion/server/internal/game"
)

type command struct {
	action    string
	gameID    string
	phaseID   uint64
	card      int
	confirmed bool
}

type receipt struct {
	command command
	message Message
}

// Dispatch handles one message from this attachment under the room lock.
func (c *Connection) Dispatch(action Action) {
	r := c.room
	r.mu.Lock()
	defer r.mu.Unlock()
	p := c.member
	if p.conn != c {
		return
	}
	now := time.Now()
	if !r.idleDeadline.IsZero() && !now.Before(r.idleDeadline) {
		r.close("SESSION_EXPIRED")
		return
	}
	if now.Sub(p.window) >= time.Second {
		p.window, p.actions = now, 0
	}
	p.actions++
	response := Message{Type: "error"}
	if validActionID(action.ID) {
		response.ActionID = action.ID
	}
	if p.actions > actionLimit {
		response.Code = ErrRateLimited.Error()
		c.reply(response)
		return
	}
	cmd, valid := action.validate()
	if !valid {
		response.Code = game.ErrInvalidInput.Error()
		c.reply(response)
		return
	}
	for _, old := range p.dedup {
		if old.message.ActionID == action.ID {
			if old.command == cmd {
				c.reply(old.message)
			} else {
				response.Code = game.ErrInvalidInput.Error()
				c.reply(response)
			}
			return
		}
	}
	if cmd.action == "leave_room" {
		c.enqueue(Message{Type: "ack", ActionID: action.ID, StateVersion: r.version + 1})
		r.removeMember(p, "LEFT_ROOM")
		r.changed()
		return
	}
	err := r.apply(p, cmd)
	if err != nil {
		response.Code = ErrorCode(err)
	} else {
		response = Message{Type: "ack", ActionID: action.ID, StateVersion: r.version + 1}
	}
	if len(p.dedup) == dedupSize {
		copy(p.dedup, p.dedup[1:])
		p.dedup = p.dedup[:dedupSize-1]
	}
	p.dedup = append(p.dedup, receipt{command: cmd, message: response})
	sent := c.enqueue(response)
	if !sent {
		r.disconnect(p, "SLOW_CLIENT")
	}
	if err == nil || !sent {
		r.changed()
	}
}

func (c *Connection) reply(message Message) {
	if !c.enqueue(message) {
		c.room.disconnect(c.member, "SLOW_CLIENT")
		c.room.changed()
	}
}

func (c *Connection) enqueue(message Message) bool {
	select {
	case c.out <- message:
		return true
	default:
		return false
	}
}

func (r *Room) apply(p *member, cmd command) error {
	switch cmd.action {
	case "start_game":
		if p.id != r.hostID {
			return game.ErrNotHost
		}
		if r.game != nil || len(r.members) < game.MinPlayers {
			return game.ErrInvalidState
		}
		if !r.allConnected() {
			return ErrPlayerDisconnected
		}
		id, err := randomID(12)
		if err != nil {
			return err
		}
		roster := make([]string, 0, len(r.members))
		for _, member := range r.members {
			roster = append(roster, member.id)
		}
		match, err := game.New(id, r.hostID, roster)
		if err != nil {
			return err
		}
		r.game = match
		return nil
	case "play_again":
		if p.id != r.hostID {
			return game.ErrNotHost
		}
		if !isTerminal(r.state()) {
			return game.ErrInvalidState
		}
		id, _, _ := r.game.Position()
		if id != cmd.gameID {
			return game.ErrStalePhase
		}
		r.stopLevel()
		r.levelLeft = 0
		r.game = nil
		r.members = slices.DeleteFunc(r.members, func(p *member) bool {
			if p.conn != nil {
				return false
			}
			r.stopGrace(p)
			p.tokenHash = [32]byte{}
			p.dedup = nil
			return true
		})
		return nil
	default:
		if r.game == nil {
			return game.ErrInvalidState
		}
		err := r.game.Apply(game.Command{
			Action: game.Action(cmd.action), PlayerID: p.id, GameID: cmd.gameID,
			PhaseID: cmd.phaseID, Card: cmd.card, Confirmed: cmd.confirmed,
		})
		if err == nil && r.state() == game.LevelClear {
			r.scheduleLevel(r.config.LevelSummary)
		}
		return err
	}
}

func (a Action) validate() (command, bool) {
	cmd := command{action: a.Type, gameID: a.GameID, phaseID: a.PhaseID}
	if !validActionID(a.ID) || len(a.GameID) > 64 {
		return cmd, false
	}
	emptyPayload := a.Payload.Card == nil && a.Payload.Confirmed == nil
	hasPhase := a.GameID != "" && a.PhaseID != 0
	switch a.Type {
	case "start_game", "leave_room":
		return cmd, emptyPayload && a.GameID == "" && a.PhaseID == 0
	case "play_again":
		return cmd, emptyPayload && a.GameID != "" && a.PhaseID == 0
	case string(game.StartRound), string(game.RequestRefocus), string(game.ResumeRound):
		return cmd, emptyPayload && hasPhase
	case string(game.PlayCard):
		if !hasPhase || a.Payload.Card == nil || a.Payload.Confirmed != nil {
			return cmd, false
		}
		cmd.card = *a.Payload.Card
		return cmd, true
	case string(game.UseStar):
		if !hasPhase || a.Payload.Confirmed == nil || a.Payload.Card != nil {
			return cmd, false
		}
		cmd.confirmed = *a.Payload.Confirmed
		return cmd, true
	default:
		return cmd, false
	}
}

func validActionID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, ch := range id {
		switch {
		case ch >= 'a' && ch <= 'z', ch >= 'A' && ch <= 'Z', ch >= '0' && ch <= '9', ch == '-', ch == '_':
		default:
			return false
		}
	}
	return true
}

func ErrorCode(err error) string {
	for _, known := range []error{
		game.ErrUnauthorized, game.ErrInvalidInput, game.ErrNotHost, game.ErrInvalidState,
		game.ErrStalePhase, game.ErrInvalidCard, game.ErrNoStars, ErrRoomNotFound,
		ErrRoomFull, ErrGameActive, ErrNicknameTaken, ErrPlayerDisconnected, ErrRateLimited,
	} {
		if errors.Is(err, known) {
			return known.Error()
		}
	}
	return "INTERNAL_ERROR"
}
