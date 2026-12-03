package game

import "slices"

// Position identifies the current phase for server-side lifecycle events.
func (g *Game) Position() (string, uint64, State) {
	return g.id, g.phaseID, g.state
}

// View is a detached game projection for one authenticated player. The
// transport adds room metadata and shapes the public wire contract.
type View struct {
	GameID          string
	PhaseID         uint64
	State           State
	Level           int
	MaxLevel        int
	Lives           int
	Stars           int
	PileTop         int // Zero means the pile is empty.
	PileCount       int
	CompletedLevels int
	LastOutcome     Outcome
	CardCounts      map[string]int
	OwnHand         []int
}

func (g *Game) ViewFor(playerID string) (View, error) {
	hand, ok := g.hands[playerID]
	if !ok {
		return View{}, ErrUnauthorized
	}
	view := View{
		GameID: g.id, PhaseID: g.phaseID, State: g.state,
		Level: g.level, MaxLevel: maxLevel, Lives: g.lives, Stars: g.stars,
		PileCount: len(g.pile), CompletedLevels: g.completedLevels,
		LastOutcome: g.lastOutcome, CardCounts: make(map[string]int, len(g.hands)),
	}
	if g.handRevealed {
		view.OwnHand = slices.Clone(hand)
	}
	view.LastOutcome.Discarded = slices.Clone(g.lastOutcome.Discarded)
	if view.PileCount > 0 {
		view.PileTop = g.pile[view.PileCount-1]
	}
	for id, cards := range g.hands {
		view.CardCounts[id] = len(cards)
	}
	return view, nil
}
