package room

import (
	"time"

	"digital-card-companion/server/internal/game"
)

func (r *Room) startGrace(p *member) {
	deadline := time.Now().Add(r.config.ReconnectGrace)
	p.deadline = deadline
	p.grace = time.AfterFunc(time.Until(deadline), func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.closed || p.deadline != deadline {
			return
		}
		r.removeMember(p, "SESSION_EXPIRED")
		r.changed()
	})
}

func (r *Room) stopGrace(p *member) {
	if p.grace != nil {
		p.grace.Stop()
		p.grace = nil
	}
	p.deadline = time.Time{}
}

func (r *Room) scheduleLevel(delay time.Duration) {
	r.stopLevel()
	id, phase, _ := r.game.Position()
	r.levelDeadline = time.Now().Add(delay)
	r.levelTimer = time.AfterFunc(time.Until(r.levelDeadline), func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.closed || r.game == nil {
			return
		}
		currentID, currentPhase, state := r.game.Position()
		if currentID != id || currentPhase != phase || state != game.LevelClear {
			return
		}
		r.stopLevel()
		if err := r.game.Advance(phase); err != nil {
			_ = r.game.Abort()
		}
		r.changed()
	})
}

func (r *Room) stopLevel() {
	if r.levelTimer != nil {
		r.levelTimer.Stop()
		r.levelTimer = nil
	}
	r.levelDeadline = time.Time{}
}

func (r *Room) updateIdleTimer() {
	if r.idleTimer != nil {
		r.idleTimer.Stop()
		r.idleTimer = nil
	}
	r.idleDeadline = time.Time{}
	if r.game != nil && !isTerminal(r.state()) {
		return
	}
	delay := r.config.ReconnectGrace
	for _, p := range r.members {
		if !p.revoked {
			delay = r.config.IdleTTL
			break
		}
	}
	deadline := time.Now().Add(delay)
	r.idleDeadline = deadline
	r.idleTimer = time.AfterFunc(time.Until(deadline), func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if !r.closed && r.idleDeadline == deadline {
			r.close("SESSION_EXPIRED")
		}
	})
}
