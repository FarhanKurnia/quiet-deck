package transport

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"digital-card-companion/server/internal/game"
	"digital-card-companion/server/internal/room"
	"github.com/gorilla/websocket"
)

const testOrigin = "http://mobile.example:5173"

func TestHTTPValidationAndCookies(t *testing.T) {
	manager := room.NewManager(room.Config{})
	t.Cleanup(manager.Close)
	handler, err := New(manager, Config{PublicOrigin: "https://mobile.example", Production: true})
	if err != nil {
		t.Fatal(err)
	}
	if recorder := httpCall(handler, "GET", "/health", "", ""); recorder.Code != http.StatusOK {
		t.Fatalf("health status = %d", recorder.Code)
	}
	checkHTTP(t, httpCall(handler, "POST", "/api/rooms", `{"nickname":"A"}`, ""), 400, "INVALID_INPUT")
	checkHTTP(t, httpCall(handler, "POST", "/api/rooms", `{"nickname":"Alpha","capacity":5}`, ""), 400, "INVALID_INPUT")
	checkHTTP(t, httpCall(handler, "POST", "/api/rooms", `{"nickname":"Alpha","unexpected":1}`, ""), 400, "INVALID_INPUT")
	checkHTTP(t, httpCall(handler, "POST", "/api/rooms", `{"nickname":"Alpha"}`, testOrigin), 403, "UNAUTHORIZED")
	checkHTTP(t, httpCall(handler, "POST", "/api/rooms/XXXXXX/join", `{"nickname":"Alpha"}`, ""), 404, "ROOM_NOT_FOUND")
	host := createRoom(t, handler, "  Alpha  ")
	if !host.cookie.HttpOnly || !host.cookie.Secure || host.cookie.SameSite != http.SameSiteStrictMode ||
		host.cookie.Path != "/ws/"+host.code {
		t.Fatal("unexpected production cookie settings")
	}
	checkHTTP(t, httpCall(handler, "POST", "/api/rooms/"+host.code+"/join", `{"nickname":"alpha"}`, ""), 409, "NICKNAME_TAKEN")
	joinRoom(t, handler, strings.ToLower(host.code), "Bravo")
	if other := createRoom(t, handler, "Other"); other.code == host.code {
		t.Fatal("room codes collided")
	}
}

func TestWebSocketRoomLifecycle(t *testing.T) {
	manager, server := networkServer(t, room.Config{ReconnectGrace: time.Second, LevelSummary: 400 * time.Millisecond})
	host := createRoom(t, server.Config.Handler, "Alpha")
	member := joinRoom(t, server.Config.Handler, host.code, "Bravo")
	other := createRoom(t, server.Config.Handler, "Other")
	originCheck(t, server, host)
	wrongRoom := host
	wrongRoom.code = other.code
	denied := dial(t, server, wrongRoom)
	if message := read(t, denied); message.Type != "session_error" || message.Snapshot != nil {
		t.Fatalf("wrong room disclosed data: %+v", message)
	}

	a, b, isolated := dial(t, server, host), dial(t, server, member), dial(t, server, other)
	lobby := snapshot(t, a, game.State("WAITING"))
	snapshot(t, b, game.State("WAITING"))
	if view := snapshot(t, isolated, game.State("WAITING")); len(view.Players) != 1 || view.Code != other.code {
		t.Fatalf("unexpected other room view: %+v", view)
	}
	if lobby.HostID != host.id || lobby.SelfID != host.id {
		t.Fatalf("invalid lobby view: %+v", lobby)
	}
	checkAction(t, b, action("start_game", "denied", nil), "NOT_HOST")
	checkAction(t, a, action("start_game", "start", nil), "")
	aPrep := snapshot(t, a, game.Preparing)
	bPrep := snapshot(t, b, game.Preparing)
	if len(aPrep.OwnHand) != 0 || len(bPrep.OwnHand) != 0 ||
		aPrep.SelfID != host.id || bPrep.SelfID != member.id || aPrep.GameID != bPrep.GameID {
		t.Fatal("preparing disclosed a hand or changed player identities")
	}
	checkHTTP(t, httpCall(server.Config.Handler, "POST", "/api/rooms/"+host.code+"/join", `{"nickname":"Charlie"}`, ""), 409, "GAME_ACTIVE")
	checkAction(t, a, cardAction("early", aPrep, 1), "INVALID_STATE")
	checkAction(t, b, action("start_round", "member-start", bPrep), "NOT_HOST")

	oldB := b
	b = dial(t, server, member)
	if replacement := snapshot(t, b, game.Preparing); len(replacement.OwnHand) != 0 {
		t.Fatal("replacement exposed the private hand before start")
	}
	expectClose(t, oldB, 4002)
	checkAction(t, a, action("start_round", "round", aPrep), "")
	aPlay := snapshot(t, a, game.Playing)
	bPlay := snapshot(t, b, game.Playing)
	if len(aPlay.OwnHand) != 1 || len(bPlay.OwnHand) != 1 || aPlay.OwnHand[0] == bPlay.OwnHand[0] {
		t.Fatal("start did not reveal each player's distinct private hand")
	}
	checkAction(t, a, cardAction("owns-only", aPlay, bPlay.OwnHand[0]), "INVALID_CARD")
	checkAction(t, b, action("request_refocus", "pause", bPlay), "")
	aPause := snapshot(t, a, game.Paused)
	snapshot(t, b, game.Paused)
	checkAction(t, a, cardAction("late", aPlay, aPlay.OwnHand[0]), "STALE_PHASE")
	checkAction(t, a, cardAction("paused", aPause, aPlay.OwnHand[0]), "INVALID_STATE")
	b.Close()
	snapshot(t, a, game.ConnectionPaused)
	b = dial(t, server, member)
	aPause = snapshot(t, a, game.Paused)
	if got := snapshot(t, b, game.Paused); !slices.Equal(got.OwnHand, bPlay.OwnHand) || got.SelfID != bPrep.SelfID {
		t.Fatal("reconnect changed identity or cards")
	}
	checkAction(t, a, action("resume_round", "resume", aPause), "")
	aPlay, bPlay = snapshot(t, a, game.Playing), snapshot(t, b, game.Playing)

	lowSocket, low, highSocket, high := a, aPlay, b, bPlay
	if low.OwnHand[0] > high.OwnHand[0] {
		lowSocket, low, highSocket, high = highSocket, high, lowSocket, low
	}
	play := cardAction("play-low", low, low.OwnHand[0])
	firstReceipt := checkAction(t, lowSocket, play, "")
	retryReceipt := checkAction(t, lowSocket, play, "")
	if firstReceipt.StateVersion != retryReceipt.StateVersion {
		t.Fatal("duplicate action did not return the original receipt")
	}
	play.Payload.Card = &high.OwnHand[0]
	checkAction(t, lowSocket, play, "INVALID_INPUT")
	if visible := snapshot(t, highSocket, game.Playing); visible.PileTop == nil || *visible.PileTop != low.OwnHand[0] || visible.PileCount != 1 {
		t.Fatalf("pile did not converge: %+v", visible)
	}
	checkAction(t, highSocket, cardAction("play-high", high, high.OwnHand[0]), "")
	clear := snapshot(t, a, game.LevelClear)
	b.Close()
	snapshot(t, a, game.ConnectionPaused)
	time.Sleep(450 * time.Millisecond)
	b = dial(t, server, member)
	resumedSummary := snapshot(t, b, game.LevelClear)
	if resumedSummary.CompletedLevels != clear.CompletedLevels || resumedSummary.Stars != clear.Stars || resumedSummary.Level != 1 {
		t.Fatalf("reconnect repeated or advanced level clear: %+v", resumedSummary)
	}
	levelTwo := snapshot(t, a, game.Preparing)
	snapshot(t, b, game.Preparing)
	if levelTwo.Level != 2 || levelTwo.PileTop != nil || len(levelTwo.OwnHand) != 0 || levelTwo.Players[0].CardCount != 2 {
		t.Fatalf("invalid second level: %+v", levelTwo)
	}
	checkAction(t, b, action("leave_room", "leave", nil), "")
	expectClose(t, b, 4003)
	aborted := snapshot(t, a, game.GameAborted)
	replay := action("play_again", "new-game", nil)
	replay.GameID = aborted.GameID
	checkAction(t, a, replay, "")
	nextLobby := snapshot(t, a, game.State("WAITING"))
	if nextLobby.Code != host.code || len(nextLobby.Players) != 1 || nextLobby.Capacity != 8 {
		t.Fatalf("play again did not retain room and capacity: %+v", nextLobby)
	}
	replacement := joinRoom(t, server.Config.Handler, host.code, "Charlie")
	d := dial(t, server, replacement)
	snapshot(t, d, game.State("WAITING"))
	additional := joinRoom(t, server.Config.Handler, host.code, "Delta")
	e := dial(t, server, additional)
	snapshot(t, e, game.State("WAITING"))
	awaitSnapshot(t, a, func(s *room.Snapshot) bool {
		return len(s.Players) == 3 && s.Players[1].Connected && s.Players[2].Connected
	})
	checkAction(t, a, action("start_game", "restart", nil), "")
	if next := snapshot(t, a, game.Preparing); next.GameID == aborted.GameID || len(next.Players) != 3 || next.Lives != 3 || next.Stars != 1 || next.MaxLevel != 12 {
		t.Fatalf("replay did not reset game: %+v", next)
	}
	write(t, isolated, action("start_game", "other-incomplete", nil))
	for {
		message := read(t, isolated)
		if message.Snapshot != nil && (message.Snapshot.Code != other.code || len(message.Snapshot.OwnHand) != 0) {
			t.Fatal("private snapshot crossed rooms")
		}
		if message.ActionID == "other-incomplete" {
			if message.Code != "INVALID_STATE" {
				t.Fatalf("unrelated room changed state: %+v", message)
			}
			break
		}
	}
	manager.Close()
	restarted := room.NewManager(room.Config{})
	t.Cleanup(restarted.Close)
	handler, err := New(restarted, Config{PublicOrigin: testOrigin})
	if err != nil {
		t.Fatal(err)
	}
	restartedServer := httptest.NewServer(handler)
	t.Cleanup(restartedServer.Close)
	if message := read(t, dial(t, restartedServer, host)); message.Type != "session_error" {
		t.Fatalf("restart accepted old session: %+v", message)
	}
}

func TestEightPlayerRoom(t *testing.T) {
	_, server := networkServer(t, room.Config{})
	handler := server.Config.Handler
	host := createRoom(t, handler, "Host")
	hostSocket := dial(t, server, host)
	checkAction(t, hostSocket, action("start_game", "alone", nil), "INVALID_STATE")

	players := []testPlayer{host}
	sockets := []*websocket.Conn{hostSocket}
	for i := 2; i <= 8; i++ {
		player := joinRoom(t, handler, host.code, fmt.Sprintf("Player %d", i))
		if i == 8 {
			checkAction(t, hostSocket, action("start_game", "offline", nil), "PLAYER_DISCONNECTED")
		}
		socket := dial(t, server, player)
		snapshot(t, socket, game.State("WAITING"))
		players = append(players, player)
		sockets = append(sockets, socket)
	}
	path := "/api/rooms/" + host.code + "/join"
	checkHTTP(t, httpCall(handler, "POST", path, `{"nickname":"Ninth"}`, ""), 409, "ROOM_FULL")
	checkAction(t, hostSocket, action("start_game", "start", nil), "")
	checkHTTP(t, httpCall(handler, "POST", path, `{"nickname":"Ninth"}`, ""), 409, "GAME_ACTIVE")

	var hostPrep *room.Snapshot
	for i, socket := range sockets {
		view := snapshot(t, socket, game.Preparing)
		if view.SelfID != players[i].id || len(view.Players) != 8 || view.Capacity != 8 ||
			view.MaxLevel != 12 || view.Lives != 5 || view.Stars != 1 || len(view.OwnHand) != 0 {
			t.Fatalf("unexpected preparation for player %d: %+v", i+1, view)
		}
		if i == 0 {
			hostPrep = view
		}
	}
	sockets[7].Close()
	if paused := snapshot(t, hostSocket, game.ConnectionPaused); len(paused.OwnHand) != 0 {
		t.Fatal("connection pause exposed a hand before start")
	}
	sockets[7] = dial(t, server, players[7])
	reconnected := snapshot(t, sockets[7], game.Preparing)
	if reconnected.SelfID != players[7].id || reconnected.GameID != hostPrep.GameID ||
		len(reconnected.OwnHand) != 0 || len(reconnected.Players) != 8 {
		t.Fatalf("pre-start reconnect exposed cards or changed the session: %+v", reconnected)
	}
	hostPrep = snapshot(t, hostSocket, game.Preparing)
	checkAction(t, hostSocket, action("start_round", "round", hostPrep), "")
	dealt := make(map[int]bool, len(players))
	for i, socket := range sockets {
		view := snapshot(t, socket, game.Playing)
		if view.SelfID != players[i].id || len(view.OwnHand) != 1 || dealt[view.OwnHand[0]] {
			t.Fatalf("start did not reveal a distinct hand for player %d: %+v", i+1, view)
		}
		dealt[view.OwnHand[0]] = true
	}

}

func TestSimultaneousActions(t *testing.T) {
	for _, withStar := range []bool{false, true} {
		name := "play_play"
		if withStar {
			name = "play_star"
		}
		t.Run(name, func(t *testing.T) {
			_, server := networkServer(t, room.Config{LevelSummary: time.Second})
			host := createRoom(t, server.Config.Handler, "Alpha")
			member := joinRoom(t, server.Config.Handler, host.code, "Bravo")
			a, b := dial(t, server, host), dial(t, server, member)
			snapshot(t, b, game.State("WAITING"))
			checkAction(t, a, action("start_game", "start", nil), "")
			aPrep := snapshot(t, a, game.Preparing)
			snapshot(t, b, game.Preparing)
			checkAction(t, a, action("start_round", "round", aPrep), "")
			aPlay, bPlay := snapshot(t, a, game.Playing), snapshot(t, b, game.Playing)
			first := cardAction("first", aPlay, aPlay.OwnHand[0])
			if withStar {
				first = action("use_star", "first", aPlay)
				yes := true
				first.Payload.Confirmed = &yes
			}
			second := cardAction("second", bPlay, bPlay.OwnHand[0])
			var wg sync.WaitGroup
			wg.Add(2)
			go func() { defer wg.Done(); write(t, a, first) }()
			go func() { defer wg.Done(); write(t, b, second) }()
			wg.Wait()
			result := snapshot(t, a, game.LevelClear)
			if result.Lives < 1 || result.CompletedLevels != 1 || result.PileCount > 2 ||
				result.Players[0].CardCount != 0 || result.Players[1].CardCount != 0 {
				t.Fatalf("race left inconsistent resources: %+v", result)
			}
			if withStar && (result.Stars == 0 && result.Lives != 2 || result.Stars == 1 && result.Lives != 1) {
				t.Fatalf("star and mistake both applied: %+v", result)
			}
		})
	}
}

func TestMissingPongAbortsAfterGrace(t *testing.T) {
	manager := room.NewManager(room.Config{ReconnectGrace: 400 * time.Millisecond})
	transport := &server{manager: manager, config: Config{PublicOrigin: testOrigin}, pingEvery: 20 * time.Millisecond, pongWait: 120 * time.Millisecond}
	s := httptest.NewServer(transport.routes())
	t.Cleanup(s.Close)
	t.Cleanup(manager.Close)
	host := createRoom(t, s.Config.Handler, "Alpha")
	member := joinRoom(t, s.Config.Handler, host.code, "Bravo")
	a, b := dial(t, s, host), dial(t, s, member)
	snapshot(t, b, game.State("WAITING"))
	checkAction(t, a, action("start_game", "start", nil), "")
	snapshot(t, a, game.Preparing)
	// Only a reads and automatically returns pong frames.
	snapshot(t, a, game.ConnectionPaused)
	if aborted := snapshot(t, a, game.GameAborted); len(aborted.OwnHand) != 0 {
		t.Fatal("abort disclosed a hand before start")
	}
	if message := read(t, dial(t, s, member)); message.Type != "session_error" {
		t.Fatalf("expired session accepted: %+v", message)
	}
}

type testPlayer struct {
	code   string
	id     string
	cookie *http.Cookie
}

func networkServer(t *testing.T, config room.Config) (*room.Manager, *httptest.Server) {
	t.Helper()
	manager := room.NewManager(config)
	handler, err := New(manager, Config{PublicOrigin: testOrigin})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Cleanup(manager.Close)
	return manager, server
}

func createRoom(t *testing.T, handler http.Handler, nickname string) testPlayer {
	t.Helper()
	return membership(t, httpCall(handler, "POST", "/api/rooms", `{"nickname":"`+nickname+`"}`, ""), http.StatusCreated)
}

func joinRoom(t *testing.T, handler http.Handler, code, nickname string) testPlayer {
	t.Helper()
	return membership(t, httpCall(handler, "POST", "/api/rooms/"+code+"/join", `{"nickname":"`+nickname+`"}`, ""), http.StatusOK)
}

func membership(t *testing.T, recorder *httptest.ResponseRecorder, status int) testPlayer {
	t.Helper()
	if recorder.Code != status {
		t.Fatalf("status = %d, want %d: %s", recorder.Code, status, recorder.Body.String())
	}
	var payload map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	cookies := recorder.Result().Cookies()
	if len(payload) != 2 || len(payload["roomCode"]) != 6 || payload["playerId"] == "" || len(cookies) != 1 {
		t.Fatal("invalid membership payload or cookie count")
	}
	return testPlayer{code: payload["roomCode"], id: payload["playerId"], cookie: cookies[0]}
}

func httpCall(handler http.Handler, method, path, body, origin string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Origin", origin)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func checkHTTP(t *testing.T, r *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var body struct{ Code string }
	if err := json.Unmarshal(r.Body.Bytes(), &body); err != nil || r.Code != status || body.Code != code {
		t.Fatalf("HTTP %d %s, want %d %s", r.Code, r.Body.String(), status, code)
	}
}

func originCheck(t *testing.T, s *httptest.Server, p testPlayer) {
	t.Helper()
	header := http.Header{"Origin": {"https://outside.example"}, "Cookie": {p.cookie.Name + "=" + p.cookie.Value}}
	socket, response, err := websocket.DefaultDialer.Dial(wsURL(s, p), header)
	if socket != nil {
		socket.Close()
	}
	if err == nil || response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatal("unexpected origin accepted")
	}
	response.Body.Close()
}

func wsURL(s *httptest.Server, p testPlayer) string {
	return "ws" + strings.TrimPrefix(s.URL, "http") + "/ws/" + p.code
}

func dial(t *testing.T, s *httptest.Server, p testPlayer) *websocket.Conn {
	t.Helper()
	header := http.Header{"Origin": {testOrigin}, "Cookie": {p.cookie.Name + "=" + p.cookie.Value}}
	socket, _, err := websocket.DefaultDialer.Dial(wsURL(s, p), header)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { socket.Close() })
	return socket
}

func read(t *testing.T, socket *websocket.Conn) room.Message {
	t.Helper()
	_ = socket.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, data, err := socket.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	var message room.Message
	if err := decode(strings.NewReader(string(data)), &message); err != nil {
		t.Fatal(err)
	}
	return message
}

func expectClose(t *testing.T, socket *websocket.Conn, code int) {
	t.Helper()
	_ = socket.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		_, _, err := socket.ReadMessage()
		if err == nil {
			continue
		}
		if !websocket.IsCloseError(err, code) {
			t.Fatalf("close = %v, want code %d", err, code)
		}
		return
	}
}

func checkAction(t *testing.T, socket *websocket.Conn, command room.Action, code string) room.Message {
	t.Helper()
	write(t, socket, command)
	for {
		result := read(t, socket)
		if result.ActionID != command.ID {
			continue
		}
		if code == "" && result.Type == "ack" && result.StateVersion > 0 || code != "" && result.Type == "error" && result.Code == code {
			return result
		}
		t.Fatalf("action %s returned %+v, want code %q", command.Type, result, code)
	}
}

func write(t *testing.T, socket *websocket.Conn, command room.Action) {
	t.Helper()
	if err := socket.WriteJSON(command); err != nil {
		t.Error(err)
	}
}

func action(kind, id string, view *room.Snapshot) room.Action {
	a := room.Action{Type: kind, ID: id}
	if view != nil {
		a.GameID, a.PhaseID = view.GameID, view.PhaseID
	}
	return a
}

func cardAction(id string, view *room.Snapshot, card int) room.Action {
	a := action("play_card", id, view)
	a.Payload.Card = &card
	return a
}

func snapshot(t *testing.T, socket *websocket.Conn, state game.State) *room.Snapshot {
	t.Helper()
	return awaitSnapshot(t, socket, func(s *room.Snapshot) bool { return s.State == state })
}

func awaitSnapshot(t *testing.T, socket *websocket.Conn, matches func(*room.Snapshot) bool) *room.Snapshot {
	t.Helper()
	for {
		if message := read(t, socket); message.Snapshot != nil && matches(message.Snapshot) {
			return message.Snapshot
		}
	}
}
