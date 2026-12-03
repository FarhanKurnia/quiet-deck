package room

import (
	"errors"
	"testing"
	"time"

	"digital-card-companion/server/internal/game"
)

func TestLobbyHostExpiryTransfersToEarliestConnectedMember(t *testing.T) {
	manager := NewManager(Config{ReconnectGrace: 100 * time.Millisecond})
	t.Cleanup(manager.Close)
	host := create(t, manager, "Host")
	first := join(t, manager, host.RoomCode, "First")
	second := join(t, manager, host.RoomCode, "Second")
	a := connect(t, manager, host)
	b := connect(t, manager, first)
	connect(t, manager, second)
	a.Disconnect()
	transferred := waitFor(t, b, func(s *Snapshot) bool { return s.HostID == first.PlayerID })
	if len(transferred.Players) != 2 || transferred.Players[1].ID != second.PlayerID {
		t.Fatalf("incorrect roster after expiry: %+v", transferred.Players)
	}
	if _, err := manager.Connect(host.RoomCode, host.Token); !errors.Is(err, game.ErrUnauthorized) {
		t.Fatalf("expired host token returned %v", err)
	}
}

func TestRoomCleanupAndActiveIdleException(t *testing.T) {
	const ttl = 70 * time.Millisecond
	manager := NewManager(Config{IdleTTL: ttl})
	t.Cleanup(manager.Close)
	lobby := create(t, manager, "Waiting")
	idle := connect(t, manager, lobby)

	host := create(t, manager, "Host")
	member := join(t, manager, host.RoomCode, "Member")
	a := connect(t, manager, host)
	connect(t, manager, member)
	a.Dispatch(Action{Type: "start_game", ID: "start"})
	preparing := waitFor(t, a, func(s *Snapshot) bool { return s.State == game.Preparing })
	select {
	case <-idle.Done():
		if _, err := manager.Join(lobby.RoomCode, "Late join"); !errors.Is(err, ErrRoomNotFound) {
			t.Fatalf("expired room accepted a join: %v", err)
		}
		if idle.CloseReason() != "SESSION_EXPIRED" || manager.lookup(lobby.RoomCode) != nil {
			t.Fatal("idle room was not fully cleaned up")
		}
	case <-time.After(time.Second):
		t.Fatal("idle room remained active")
	}
	r := manager.lookup(host.RoomCode)
	if r == nil {
		t.Fatal("active game expired with the idle lobby")
	}
	r.mu.Lock()
	deadline := r.idleDeadline
	r.mu.Unlock()
	if !deadline.IsZero() {
		t.Fatal("active game retained idle timeout")
	}
	a.Dispatch(Action{Type: "start_round", ID: "round", GameID: preparing.GameID, PhaseID: preparing.PhaseID})
	waitFor(t, a, func(s *Snapshot) bool { return s.State == game.Playing })
}

func TestSlowClientDoesNotBlockRoom(t *testing.T) {
	manager := NewManager(Config{})
	t.Cleanup(manager.Close)
	host := create(t, manager, "Host")
	member := join(t, manager, host.RoomCode, "Member")
	a := connect(t, manager, host)
	b := connect(t, manager, member)
	a.Dispatch(Action{Type: "start_game", ID: "start"})
	waitFor(t, a, func(s *Snapshot) bool { return s.State == game.Preparing })

	// B never drains its subscription. Replacing A repeatedly fills B's queue
	// without overflowing the current host's queue.
	for i := 0; i < outboundSize; i++ {
		a = connect(t, manager, host)
		<-a.Messages()
	}
	select {
	case <-b.Done():
		if b.CloseReason() != "SLOW_CLIENT" {
			t.Fatalf("closed for %s", b.CloseReason())
		}
	default:
		t.Fatal("slow client retained an overfull queue")
	}
	b = connect(t, manager, member)
	waitFor(t, b, func(s *Snapshot) bool { return s.State == game.Preparing })
}

func create(t *testing.T, manager *Manager, nickname string) Membership {
	t.Helper()
	member, err := manager.Create(nickname)
	if err != nil {
		t.Fatal(err)
	}
	return member
}

func join(t *testing.T, manager *Manager, code, nickname string) Membership {
	t.Helper()
	member, err := manager.Join(code, nickname)
	if err != nil {
		t.Fatal(err)
	}
	return member
}

func connect(t *testing.T, manager *Manager, member Membership) *Connection {
	t.Helper()
	conn, err := manager.Connect(member.RoomCode, member.Token)
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

func waitFor(t *testing.T, conn *Connection, matches func(*Snapshot) bool) *Snapshot {
	t.Helper()
	timeout := time.NewTimer(time.Second)
	defer timeout.Stop()
	for {
		select {
		case message, ok := <-conn.Messages():
			if !ok {
				t.Fatalf("connection closed: %s", conn.CloseReason())
			}
			if message.Snapshot != nil && matches(message.Snapshot) {
				return message.Snapshot
			}
		case <-timeout.C:
			t.Fatal("snapshot not received")
		}
	}
}
