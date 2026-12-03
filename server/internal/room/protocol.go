package room

import "digital-card-companion/server/internal/game"

type Action struct {
	Type    string  `json:"type"`
	ID      string  `json:"actionId"`
	GameID  string  `json:"gameId,omitempty"`
	PhaseID uint64  `json:"phaseId,omitempty"`
	Payload Payload `json:"payload,omitempty"`
}

type Payload struct {
	Card      *int  `json:"card,omitempty"`
	Confirmed *bool `json:"confirmed,omitempty"`
}

type Message struct {
	Type         string    `json:"type"`
	ActionID     string    `json:"actionId,omitempty"`
	StateVersion uint64    `json:"stateVersion,omitempty"`
	Code         string    `json:"code,omitempty"`
	Snapshot     *Snapshot `json:"snapshot,omitempty"`
}

type Snapshot struct {
	Code            string     `json:"code"`
	Capacity        int        `json:"capacity"`
	HostID          string     `json:"hostId"`
	StateVersion    uint64     `json:"stateVersion"`
	Players         []Player   `json:"players"`
	State           game.State `json:"state"`
	GameID          string     `json:"gameId,omitempty"`
	PhaseID         uint64     `json:"phaseId,omitempty"`
	Level           int        `json:"level"`
	MaxLevel        int        `json:"maxLevel"`
	Lives           int        `json:"lives"`
	Stars           int        `json:"stars"`
	PileTop         *int       `json:"pileTop"`
	PileCount       int        `json:"pileCount"`
	CompletedLevels int        `json:"completedLevels"`
	LastOutcome     *Outcome   `json:"lastOutcome,omitempty"`
	SelfID          string     `json:"selfId"`
	OwnHand         []int      `json:"ownHand"`
}

type Player struct {
	ID        string `json:"id"`
	Nickname  string `json:"nickname"`
	Connected bool   `json:"connected"`
	CardCount int    `json:"cardCount"`
}

type Outcome struct {
	Kind       game.OutcomeKind `json:"kind,omitempty"`
	PlayedCard int              `json:"playedCard,omitempty"`
	Discarded  []int            `json:"discarded,omitempty"`
	Reward     *Reward          `json:"reward,omitempty"`
}

type Reward struct {
	Kind  game.RewardKind `json:"kind"`
	Added int             `json:"added"`
}

func (r *Room) snapshot(recipient *member) Snapshot {
	s := Snapshot{
		Code: r.code, Capacity: game.MaxPlayers, HostID: r.hostID, StateVersion: r.version,
		State: waiting, SelfID: recipient.id, OwnHand: []int{},
		Players: make([]Player, 0, len(r.members)),
	}
	var view game.View
	if r.game != nil {
		view, _ = r.game.ViewFor(recipient.id)
		s.State, s.GameID, s.PhaseID = view.State, view.GameID, view.PhaseID
		s.Level, s.MaxLevel = view.Level, view.MaxLevel
		s.Lives, s.Stars = view.Lives, view.Stars
		s.PileCount, s.CompletedLevels = view.PileCount, view.CompletedLevels
		if view.PileCount > 0 {
			s.PileTop = &view.PileTop
		}
		s.OwnHand = append(s.OwnHand, view.OwnHand...)
		outcome := view.LastOutcome
		if outcome.Kind != "" || outcome.Reward.Kind != "" {
			s.LastOutcome = &Outcome{Kind: outcome.Kind, PlayedCard: outcome.PlayedCard, Discarded: outcome.Discarded}
			if outcome.Reward.Kind != "" {
				s.LastOutcome.Reward = &Reward{Kind: outcome.Reward.Kind, Added: outcome.Reward.Added}
			}
		}
	}
	for _, p := range r.members {
		s.Players = append(s.Players, Player{
			ID: p.id, Nickname: p.nickname, Connected: p.conn != nil, CardCount: view.CardCounts[p.id],
		})
	}
	return s
}
