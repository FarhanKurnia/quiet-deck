package game

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"slices"
)

const deckSize = 100

func shuffledDeck() ([deckSize]int, error) {
	var deck [deckSize]int
	for i := range deck {
		deck[i] = i + 1
	}
	for i := len(deck) - 1; i > 0; i-- {
		index, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return deck, fmt.Errorf("shuffle deck: %w", err)
		}
		j := int(index.Int64())
		deck[i], deck[j] = deck[j], deck[i]
	}
	return deck, nil
}

func (g *Game) deal(level int) error {
	deck, err := g.nextDeck()
	if err != nil {
		return err
	}
	hands := make(map[string][]int, len(g.playerIDs))
	for i, playerID := range g.playerIDs {
		start := i * level
		hand := slices.Clone(deck[start : start+level])
		slices.Sort(hand)
		hands[playerID] = hand
	}
	g.hands = hands
	g.handRevealed = false
	g.level = level
	g.pile = nil
	g.discarded = nil
	g.lastOutcome = Outcome{}
	g.transition(Preparing)
	return nil
}
