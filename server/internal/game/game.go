// Package game implements the rules for one match. Its room owns the game and
// serializes both commands and reads.
package game

import (
	"errors"
	"slices"
)

type State string

const (
	Preparing        State = "PREPARING"
	Playing          State = "PLAYING"
	Paused           State = "PAUSED"
	LevelClear       State = "LEVEL_CLEAR"
	ConnectionPaused State = "CONNECTION_PAUSED"
	Victory          State = "VICTORY"
	GameOver         State = "GAME_OVER"
	GameAborted      State = "GAME_ABORTED"
)

type Action string

const (
	StartRound     Action = "start_round"
	PlayCard       Action = "play_card"
	UseStar        Action = "use_star"
	RequestRefocus Action = "request_refocus"
	ResumeRound    Action = "resume_round"
)

type Command struct {
	Action    Action
	PlayerID  string
	GameID    string
	PhaseID   uint64
	Card      int
	Confirmed bool
}

var (
	ErrInvalidInput = errors.New("INVALID_INPUT")
	ErrUnauthorized = errors.New("UNAUTHORIZED")
	ErrNotHost      = errors.New("NOT_HOST")
	ErrInvalidState = errors.New("INVALID_STATE")
	ErrStalePhase   = errors.New("STALE_PHASE")
	ErrInvalidCard  = errors.New("INVALID_CARD")
	ErrNoStars      = errors.New("NO_STARS")
)

const (
	MinPlayers = 2
	MaxPlayers = 8
	maxLevel   = 12
	maxLives   = 5
	maxStars   = 3
)

type OutcomeKind string

const (
	Mistake  OutcomeKind = "MISTAKE"
	StarUsed OutcomeKind = "STAR_USED"
	Refocus  OutcomeKind = "REFOCUS"
)

type RewardKind string

const (
	LifeReward RewardKind = "LIFE"
	StarReward RewardKind = "STAR"
)

type Reward struct {
	Kind  RewardKind
	Added int
}

type Outcome struct {
	Kind       OutcomeKind
	PlayedCard int
	Discarded  []int
	Reward     Reward
}

type Game struct {
	id               string
	hostID           string
	playerIDs        []string
	state            State
	phaseID          uint64
	level            int
	lives            int
	stars            int
	hands            map[string][]int
	handRevealed     bool
	pile             []int
	discarded        []int
	completedLevels  int
	lastOutcome      Outcome
	stateBeforePause State
	nextDeck         func() ([deckSize]int, error)
}

// New starts a match for the roster supplied by the room.
func New(id, hostID string, playerIDs []string) (*Game, error) {
	return newGame(id, hostID, playerIDs, shuffledDeck)
}

func newGame(id, hostID string, playerIDs []string, nextDeck func() ([deckSize]int, error)) (*Game, error) {
	if len(playerIDs) < MinPlayers || len(playerIDs) > MaxPlayers {
		return nil, ErrInvalidInput
	}
	if id == "" || hostID == "" {
		return nil, ErrInvalidInput
	}
	roster := make(map[string]bool, len(playerIDs))
	for _, playerID := range playerIDs {
		if playerID == "" || roster[playerID] {
			return nil, ErrInvalidInput
		}
		roster[playerID] = true
	}
	if !roster[hostID] {
		return nil, ErrInvalidInput
	}
	g := &Game{
		id: id, hostID: hostID, playerIDs: slices.Clone(playerIDs),
		lives: min(len(playerIDs), maxLives), stars: 1, nextDeck: nextDeck,
	}
	if err := g.deal(1); err != nil {
		return nil, err
	}
	return g, nil
}

// Apply validates and resolves a single player command.
func (g *Game) Apply(command Command) error {
	if _, ok := g.hands[command.PlayerID]; !ok {
		return ErrUnauthorized
	}
	if command.GameID != g.id || command.PhaseID != g.phaseID {
		return ErrStalePhase
	}
	switch command.Action {
	case StartRound:
		return g.beginRound(command.PlayerID, Preparing)
	case ResumeRound:
		return g.beginRound(command.PlayerID, Paused)
	case PlayCard:
		return g.play(command.PlayerID, command.Card)
	case UseStar:
		return g.useStar(command.PlayerID, command.Confirmed)
	case RequestRefocus:
		if g.state != Playing {
			return ErrInvalidState
		}
		g.resolve(Outcome{Kind: Refocus})
		return nil
	default:
		return ErrInvalidInput
	}
}

func (g *Game) beginRound(playerID string, from State) error {
	if playerID != g.hostID {
		return ErrNotHost
	}
	if g.state != from {
		return ErrInvalidState
	}
	g.lastOutcome = Outcome{}
	g.handRevealed = true
	g.transition(Playing)
	return nil
}

func (g *Game) play(playerID string, card int) error {
	if g.state != Playing {
		return ErrInvalidState
	}
	hand := g.hands[playerID]
	if len(hand) == 0 || card != hand[0] {
		return ErrInvalidCard
	}
	g.hands[playerID] = hand[1:]
	g.pile = append(g.pile, card)

	var discarded []int
	for _, id := range g.playerIDs {
		hand := g.hands[id]
		lower, _ := slices.BinarySearch(hand, card)
		discarded = append(discarded, hand[:lower]...)
		g.hands[id] = hand[lower:]
	}
	outcome := Outcome{}
	if len(discarded) > 0 {
		g.lives--
		outcome = Outcome{Kind: Mistake, PlayedCard: card, Discarded: discarded}
	}
	g.resolve(outcome)
	return nil
}

func (g *Game) useStar(playerID string, confirmed bool) error {
	if playerID != g.hostID {
		return ErrNotHost
	}
	if g.state != Playing {
		return ErrInvalidState
	}
	if !confirmed {
		return ErrInvalidInput
	}
	if g.stars == 0 {
		return ErrNoStars
	}
	if g.allHandsEmpty() {
		return ErrInvalidState
	}
	outcome := Outcome{Kind: StarUsed}
	g.stars--
	for _, id := range g.playerIDs {
		hand := g.hands[id]
		if len(hand) > 0 {
			outcome.Discarded = append(outcome.Discarded, hand[0])
			g.hands[id] = hand[1:]
		}
	}
	g.resolve(outcome)
	return nil
}

func (g *Game) resolve(outcome Outcome) {
	slices.Sort(outcome.Discarded)
	g.discarded = append(g.discarded, outcome.Discarded...)
	switch {
	case g.lives == 0:
		g.transition(GameOver)
	case g.allHandsEmpty():
		g.completedLevels++
		outcome.Reward = g.applyReward()
		if g.level == maxLevel {
			g.transition(Victory)
		} else {
			g.transition(LevelClear)
		}
	case outcome.Kind != "":
		g.transition(Paused)
	}
	g.lastOutcome = outcome
}

func (g *Game) allHandsEmpty() bool {
	for _, hand := range g.hands {
		if len(hand) > 0 {
			return false
		}
	}
	return true
}

func (g *Game) applyReward() Reward {
	switch g.level {
	case 2, 5, 8:
		added := min(1, maxStars-g.stars)
		g.stars += added
		return Reward{Kind: StarReward, Added: added}
	case 3, 6, 9:
		added := min(1, maxLives-g.lives)
		g.lives += added
		return Reward{Kind: LifeReward, Added: added}
	default:
		return Reward{}
	}
}

// Advance is called by the room's level-summary timer for the current game.
func (g *Game) Advance(phaseID uint64) error {
	if phaseID != g.phaseID {
		return ErrStalePhase
	}
	if g.state != LevelClear {
		return ErrInvalidState
	}
	return g.deal(g.level + 1)
}

func (g *Game) PauseForDisconnect() error {
	switch g.state {
	case Preparing, Playing, Paused, LevelClear:
		g.stateBeforePause = g.state
		g.transition(ConnectionPaused)
		return nil
	default:
		return ErrInvalidState
	}
}

// RestoreAfterReconnect is called once the room confirms the full roster is online.
func (g *Game) RestoreAfterReconnect() error {
	if g.state != ConnectionPaused {
		return ErrInvalidState
	}
	next := g.stateBeforePause
	if next == Playing {
		next = Paused
		g.lastOutcome = Outcome{Kind: Refocus}
	}
	g.stateBeforePause = ""
	g.transition(next)
	return nil
}

func (g *Game) Abort() error {
	switch g.state {
	case Preparing, Playing, Paused, LevelClear, ConnectionPaused:
		g.stateBeforePause = ""
		g.transition(GameAborted)
		return nil
	default:
		return ErrInvalidState
	}
}

func (g *Game) transition(next State) {
	g.state = next
	g.phaseID++
}
