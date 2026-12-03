package game

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
)

var playerIDs = []string{"a", "b", "c", "d", "e", "f", "g", "h"}

func TestSetupAndProgression(t *testing.T) {
	for players, startingLives := range map[int]int{2: 2, 3: 3, 4: 4, 5: 5, 6: 5, 7: 5, 8: 5} {
		t.Run(fmt.Sprint(players), func(t *testing.T) {
			calls := 0
			g, err := newGame("match", "a", playerIDs[:players], func() ([deckSize]int, error) {
				calls++
				// Cards from earlier levels can be dealt again on the next level.
				return deckWithPrefix(), nil
			})
			requireError(t, err, nil)
			expectedStars, expectedLives := 1, startingLives
			for level := 1; level <= 12; level++ {
				view := viewFor(t, g, "a")
				if view.State != Preparing || view.Level != level || view.MaxLevel != 12 ||
					view.PileCount != 0 || view.PileTop != 0 || len(g.discarded) != 0 || calls != level ||
					view.Lives != expectedLives || view.Stars != expectedStars {
					t.Fatalf("level %d setup = %+v, shuffle calls = %d", level, view, calls)
				}
				if len(view.OwnHand) != 0 || view.CardCounts["a"] != level {
					t.Fatalf("level %d exposed the hand before start: %+v", level, view)
				}
				requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
				seen := map[int]bool{}
				for _, id := range playerIDs[:players] {
					hand := viewFor(t, g, id).OwnHand
					if len(hand) != level || !slices.IsSorted(hand) {
						t.Fatalf("level %d hand = %v for %s", level, hand, id)
					}
					for _, card := range hand {
						if card < 1 || card > 100 || seen[card] {
							t.Fatalf("invalid or repeated card %d in level %d", card, level)
						}
						seen[card] = true
					}
				}
				playAllCards(t, g)
				var reward Reward
				switch level {
				case 2, 5, 8:
					added := min(1, 3-expectedStars)
					expectedStars += added
					reward = Reward{Kind: StarReward, Added: added}
				case 3, 6, 9:
					added := min(1, 5-expectedLives)
					expectedLives += added
					reward = Reward{Kind: LifeReward, Added: added}
				}
				view = viewFor(t, g, "a")
				wantState := LevelClear
				if level == 12 {
					wantState = Victory
				}
				if view.CompletedLevels != level || view.Lives != expectedLives ||
					view.Stars != expectedStars || view.LastOutcome.Reward != reward || view.State != wantState {
					t.Fatalf("level %d result = %+v, want state %s and reward %+v", level, view, wantState, reward)
				}
				if wantState == LevelClear {
					requireError(t, g.Advance(view.PhaseID), nil)
					requireError(t, g.Advance(view.PhaseID), ErrStalePhase)
				} else {
					assertTerminal(t, g)
				}
			}
		})
	}
}

func TestProductionDeckIsPermutation(t *testing.T) {
	deck, err := shuffledDeck()
	requireError(t, err, nil)
	slices.Sort(deck[:])
	for i, card := range deck {
		if card != i+1 {
			t.Fatalf("deck[%d] = %d, want %d", i, card, i+1)
		}
	}
}

func TestInvalidRoster(t *testing.T) {
	for _, roster := range [][]string{{"a"}, {"a", "a"}, {"a", ""}, {"b", "c"}, {"a", "b", "c", "d", "e", "f", "g", "h", "i"}} {
		_, err := New("match", "a", roster)
		requireError(t, err, ErrInvalidInput)
	}
}

func TestPlayValidationAndRefocus(t *testing.T) {
	g := gameWithDeck(t, 2)
	clearLevel(t, g)
	requireError(t, g.Advance(g.phaseID), nil)
	reject(t, g, command(g, "a", PlayCard, 1), ErrInvalidState)
	reject(t, g, command(g, "b", StartRound, 0), ErrNotHost)
	requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
	reject(t, g, command(g, "a", PlayCard, 2), ErrInvalidCard)
	reject(t, g, command(g, "a", PlayCard, 3), ErrInvalidCard)
	reject(t, g, command(g, "visitor", PlayCard, 1), ErrUnauthorized)
	otherGame := command(g, "a", PlayCard, 1)
	otherGame.GameID = "old-match"
	reject(t, g, otherGame, ErrStalePhase)

	first := command(g, "a", PlayCard, 1)
	second := command(g, "a", PlayCard, 2)
	requireError(t, g.Apply(first), nil)
	reject(t, g, first, ErrInvalidCard)
	requireError(t, g.Apply(second), nil)
	beforePause := viewFor(t, g, "b")
	bPlay := command(g, "b", PlayCard, 3)
	// A player with an empty hand can still ask for refocus.
	requireError(t, g.Apply(command(g, "a", RequestRefocus, 0)), nil)
	reject(t, g, bPlay, ErrStalePhase)
	reject(t, g, command(g, "b", PlayCard, 3), ErrInvalidState)
	reject(t, g, command(g, "b", ResumeRound, 0), ErrNotHost)
	requireError(t, g.Apply(command(g, "a", ResumeRound, 0)), nil)
	afterResume := viewFor(t, g, "b")
	beforePause.PhaseID = afterResume.PhaseID
	if !reflect.DeepEqual(beforePause, afterResume) || afterResume.PileTop != 2 {
		t.Fatalf("resume changed gameplay data: before %+v, after %+v", beforePause, afterResume)
	}
}

func TestMistakeDiscardsAllLowerCardsForOneLife(t *testing.T) {
	g := gameWithDeck(t, 3, 46, 82, 17, 95, 38, 57)
	clearLevel(t, g)
	requireError(t, g.Advance(g.phaseID), nil)
	requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
	star := command(g, "a", UseStar, 0)
	requireError(t, g.Apply(command(g, "a", PlayCard, 46)), nil)
	reject(t, g, star, ErrStalePhase)
	view := viewFor(t, g, "a")
	if view.State != Paused || view.Lives != 2 || view.Stars != 1 || view.PileTop != 46 || view.PileCount != 1 ||
		view.LastOutcome.Kind != Mistake || view.LastOutcome.PlayedCard != 46 ||
		!slices.Equal(view.LastOutcome.Discarded, []int{17, 38}) {
		t.Fatalf("mistake view = %+v", view)
	}
	for id, want := range map[string][]int{"a": {82}, "b": {95}, "c": {57}} {
		if hand := viewFor(t, g, id).OwnHand; !slices.Equal(hand, want) {
			t.Fatalf("hand %s = %v, want %v", id, hand, want)
		}
	}
	requireError(t, g.Apply(command(g, "a", ResumeRound, 0)), nil)
	requireError(t, g.Apply(command(g, "c", PlayCard, 57)), nil)
}

func TestMistakeOnLastCardPrioritizesZeroLife(t *testing.T) {
	for _, finalLife := range []bool{false, true} {
		t.Run(fmt.Sprint(finalLife), func(t *testing.T) {
			g := gameWithDeck(t, 2, 10, 40, 20, 30)
			if finalLife {
				requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
				requireError(t, g.Apply(command(g, "b", PlayCard, 40)), nil)
			} else {
				clearLevel(t, g)
			}
			requireError(t, g.Advance(g.phaseID), nil)
			requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
			requireError(t, g.Apply(command(g, "a", PlayCard, 10)), nil)
			requireError(t, g.Apply(command(g, "a", PlayCard, 40)), nil)
			view := viewFor(t, g, "a")
			wantState, wantCompleted, wantStars, wantLives := LevelClear, 2, 2, 1
			if finalLife {
				wantState, wantCompleted, wantStars, wantLives = GameOver, 1, 1, 0
			}
			if view.State != wantState || view.CompletedLevels != wantCompleted || view.Stars != wantStars ||
				view.Lives != wantLives || view.PileTop != 40 || view.LastOutcome.Kind != Mistake ||
				!slices.Equal(view.LastOutcome.Discarded, []int{20, 30}) || !g.allHandsEmpty() {
				t.Fatalf("unexpected result: %+v", view)
			}
			if finalLife {
				assertTerminal(t, g)
			}
		})
	}
}

func TestStarSkipsEmptyHandAndRejectsStalePlay(t *testing.T) {
	g := gameWithDeck(t, 2, 10, 20, 30, 40)
	clearLevel(t, g)
	requireError(t, g.Advance(g.phaseID), nil)
	requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
	unconfirmed := command(g, "a", UseStar, 0)
	unconfirmed.Confirmed = false
	reject(t, g, unconfirmed, ErrInvalidInput)
	reject(t, g, command(g, "b", UseStar, 0), ErrNotHost)
	requireError(t, g.Apply(command(g, "a", PlayCard, 10)), nil)
	requireError(t, g.Apply(command(g, "a", PlayCard, 20)), nil)
	play := command(g, "b", PlayCard, 30)
	star := command(g, "a", UseStar, 0)
	requireError(t, g.Apply(star), nil)
	reject(t, g, star, ErrStalePhase)
	reject(t, g, play, ErrStalePhase)
	view := viewFor(t, g, "b")
	if view.State != Paused || view.Lives != 2 || view.Stars != 0 || view.PileTop != 20 || view.PileCount != 2 ||
		view.LastOutcome.Kind != StarUsed || !slices.Equal(view.LastOutcome.Discarded, []int{30}) ||
		!slices.Equal(view.OwnHand, []int{40}) {
		t.Fatalf("star view = %+v", view)
	}
	requireError(t, g.Apply(command(g, "a", ResumeRound, 0)), nil)
	reject(t, g, command(g, "a", UseStar, 0), ErrNoStars)
}

func TestStarCanClearLevelAndGrantReward(t *testing.T) {
	g := gameWithDeck(t, 2, 10, 30, 20, 40)
	clearLevel(t, g)
	requireError(t, g.Advance(g.phaseID), nil)
	requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
	requireError(t, g.Apply(command(g, "a", PlayCard, 10)), nil)
	requireError(t, g.Apply(command(g, "b", PlayCard, 20)), nil)
	star := command(g, "a", UseStar, 0)
	requireError(t, g.Apply(star), nil)
	reject(t, g, star, ErrStalePhase)
	view := viewFor(t, g, "a")
	if view.State != LevelClear || view.CompletedLevels != 2 || view.Lives != 2 || view.Stars != 1 ||
		view.PileTop != 20 || view.PileCount != 2 || view.LastOutcome.Kind != StarUsed ||
		view.LastOutcome.Reward != (Reward{Kind: StarReward, Added: 1}) ||
		!slices.Equal(view.LastOutcome.Discarded, []int{30, 40}) || !g.allHandsEmpty() {
		t.Fatalf("star clear view = %+v", view)
	}
	requireError(t, g.Advance(g.phaseID), nil)
	if len(g.discarded) != 0 || len(g.pile) != 0 {
		t.Fatal("next deal must reset discard and pile")
	}
}

func TestLevelEightGrantsStarAndContinuesWhenBelowCap(t *testing.T) {
	g := gameWithDeck(t, 4)
	requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
	requireError(t, g.Apply(command(g, "a", UseStar, 0)), nil)
	requireError(t, g.Advance(g.phaseID), nil)
	for g.level < 8 {
		clearLevel(t, g)
		requireError(t, g.Advance(g.phaseID), nil)
	}
	clearLevel(t, g)
	summary := viewFor(t, g, "a")
	if summary.State != LevelClear || summary.Stars != 3 || summary.LastOutcome.Reward != (Reward{Kind: StarReward, Added: 1}) {
		t.Fatalf("level eight reward = %+v", summary)
	}
}

func TestFailedDealKeepsLevelClearIntact(t *testing.T) {
	g := gameWithDeck(t, 2)
	clearLevel(t, g)
	before := viewFor(t, g, "a")
	shuffleError := errors.New("random source unavailable")
	g.nextDeck = func() ([deckSize]int, error) { return [deckSize]int{}, shuffleError }
	requireError(t, g.Advance(before.PhaseID), shuffleError)
	after := viewFor(t, g, "a")
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("failed deal changed state: before %+v, after %+v", before, after)
	}
}

func TestConnectionPauseRestoresGameplay(t *testing.T) {
	for _, original := range []State{Preparing, Playing, Paused, LevelClear} {
		t.Run(string(original), func(t *testing.T) {
			g := gameWithDeck(t, 2)
			clearLevel(t, g)
			requireError(t, g.Advance(g.phaseID), nil)
			switch original {
			case Playing:
				requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
				requireError(t, g.Apply(command(g, "a", PlayCard, 1)), nil)
			case Paused:
				requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
				requireError(t, g.Apply(command(g, "b", PlayCard, 3)), nil)
			case LevelClear:
				clearLevel(t, g)
			}
			before := viewFor(t, g, "b")
			requireError(t, g.PauseForDisconnect(), nil)
			if g.state != ConnectionPaused {
				t.Fatalf("state after pause = %s", g.state)
			}
			requireError(t, g.PauseForDisconnect(), ErrInvalidState)
			requireError(t, g.Advance(before.PhaseID), ErrStalePhase)
			requireError(t, g.RestoreAfterReconnect(), nil)
			after := viewFor(t, g, "b")
			if after.PhaseID == before.PhaseID {
				t.Fatal("reconnect reused phase ID")
			}
			before.PhaseID = after.PhaseID
			if original == Playing {
				before.State = Paused
				before.LastOutcome = Outcome{Kind: Refocus}
			}
			if !reflect.DeepEqual(before, after) {
				t.Fatalf("before %+v, after reconnect %+v", before, after)
			}
			if original == LevelClear {
				requireError(t, g.Advance(g.phaseID), nil)
				if g.stars != before.Stars || g.completedLevels != before.CompletedLevels {
					t.Fatal("reconnect awarded level reward again")
				}
			}
		})
	}
}

func TestAbortAndDetachedViews(t *testing.T) {
	g := gameWithDeck(t, 2, 23, 34, 56, 78)
	requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
	host := viewFor(t, g, "a")
	member := viewFor(t, g, "b")
	if !slices.Equal(host.OwnHand, []int{23}) || !slices.Equal(member.OwnHand, []int{34}) {
		t.Fatalf("incorrect private hands for host or member")
	}
	host.OwnHand[0] = 100
	host.CardCounts["b"] = 0
	if fresh := viewFor(t, g, "a"); fresh.OwnHand[0] != 23 || fresh.CardCounts["b"] != 1 {
		t.Fatal("view aliases engine state")
	}
	_, err := g.ViewFor("visitor")
	requireError(t, err, ErrUnauthorized)
	requireError(t, g.Apply(command(g, "b", PlayCard, 34)), nil)
	outcome := viewFor(t, g, "a").LastOutcome
	outcome.Discarded[0] = 100
	if viewFor(t, g, "a").LastOutcome.Discarded[0] != 23 {
		t.Fatal("public outcome aliases engine state")
	}
	requireError(t, g.PauseForDisconnect(), nil)
	requireError(t, g.Abort(), nil)
	if g.state != GameAborted {
		t.Fatalf("state after abort = %s", g.state)
	}
	assertTerminal(t, g)
}

func assertTerminal(t *testing.T, g *Game) {
	t.Helper()
	for _, action := range []Action{StartRound, PlayCard, UseStar, RequestRefocus, ResumeRound} {
		reject(t, g, command(g, "a", action, 1), ErrInvalidState)
	}
	requireError(t, g.Advance(g.phaseID), ErrInvalidState)
	requireError(t, g.PauseForDisconnect(), ErrInvalidState)
	requireError(t, g.RestoreAfterReconnect(), ErrInvalidState)
	requireError(t, g.Abort(), ErrInvalidState)
}

func deckWithPrefix(prefix ...int) [deckSize]int {
	var deck [deckSize]int
	copy(deck[:], prefix)
	i := len(prefix)
	for card := 1; card <= deckSize; card++ {
		if !slices.Contains(prefix, card) {
			deck[i] = card
			i++
		}
	}
	return deck
}

func gameWithDeck(t *testing.T, count int, prefix ...int) *Game {
	t.Helper()
	g, err := newGame("match", "a", playerIDs[:count], func() ([deckSize]int, error) {
		return deckWithPrefix(prefix...), nil
	})
	requireError(t, err, nil)
	return g
}

func clearLevel(t *testing.T, g *Game) {
	t.Helper()
	requireError(t, g.Apply(command(g, "a", StartRound, 0)), nil)
	playAllCards(t, g)
}

func playAllCards(t *testing.T, g *Game) {
	t.Helper()
	for g.state == Playing {
		lowest, owner := 101, ""
		for _, id := range g.playerIDs {
			hand := viewFor(t, g, id).OwnHand
			if len(hand) > 0 && hand[0] < lowest {
				lowest, owner = hand[0], id
			}
		}
		requireError(t, g.Apply(command(g, owner, PlayCard, lowest)), nil)
	}
}

func command(g *Game, playerID string, action Action, card int) Command {
	return Command{Action: action, PlayerID: playerID, GameID: g.id, PhaseID: g.phaseID, Card: card, Confirmed: true}
}

func viewFor(t *testing.T, g *Game, playerID string) View {
	t.Helper()
	view, err := g.ViewFor(playerID)
	requireError(t, err, nil)
	return view
}

func reject(t *testing.T, g *Game, cmd Command, want error) {
	t.Helper()
	before := make([]View, len(g.playerIDs))
	for i, id := range g.playerIDs {
		before[i] = viewFor(t, g, id)
	}
	requireError(t, g.Apply(cmd), want)
	for i, id := range g.playerIDs {
		after := viewFor(t, g, id)
		if !reflect.DeepEqual(before[i], after) {
			t.Fatalf("rejected action %v mutated state: before %+v, after %+v", cmd.Action, before[i], after)
		}
	}
}

func requireError(t *testing.T, actual, expected error) {
	t.Helper()
	if !errors.Is(actual, expected) {
		t.Fatalf("error = %v, want %v", actual, expected)
	}
}
