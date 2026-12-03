package transport

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"digital-card-companion/server/internal/room"
	"github.com/gorilla/websocket"
)

func TestProductionRoutes(t *testing.T) {
	dir := t.TempDir()
	manager := room.NewManager(room.Config{})
	t.Cleanup(manager.Close)
	config := Config{Production: true, StaticDir: dir}
	server := httptest.NewUnstartedServer(nil)
	t.Cleanup(server.Close)
	config.PublicOrigin = "https://" + server.Listener.Addr().String()
	if _, err := New(manager, config); err == nil {
		t.Fatal("expected startup to reject missing assets")
	}
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	const index = "<html><script src=\"/assets/app.js\"></script></html>"
	for name, content := range map[string]string{"index.html": index, "assets/app.js": "export {}"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	handler, err := New(manager, config)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method string
		path   string
		status int
		html   bool
	}{
		{"GET", "/", 200, true},
		{"GET", "/?room=ABCDEF", 200, true},
		{"GET", "/room/ABCDEF", 200, true},
		{"GET", "/room/ABCDEF/", 200, true},
		{"HEAD", "/room/ABCDEF", 200, false},
		{"GET", "/room/invalid", 404, false},
		{"GET", "/assets/app.js", 200, false},
		{"GET", "/assets/missing.js", 404, false},
		{"GET", "/api/missing", 404, false},
		{"GET", "/ws/missing/extra", 404, false},
		{"POST", "/room/ABCDEF", 404, false},
		{"GET", "/health", 200, false},
	} {
		recorder := httpCall(handler, tc.method, tc.path, "", "")
		if recorder.Code != tc.status || strings.Contains(recorder.Body.String(), index) != tc.html {
			t.Errorf("%s %s: status %d, body %q", tc.method, tc.path, recorder.Code, recorder.Body.String())
		}
		if tc.html && recorder.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("SPA response %s must be revalidated", tc.path)
		}
	}

	player := createRoom(t, handler, "Smoke Host")
	server.Config.Handler = handler
	server.StartTLS()
	if !player.cookie.Secure {
		t.Fatal("production cookie must be Secure")
	}
	// Use the same trust configuration as the TLS test server's HTTP client.
	trust := server.Client().Transport.(*http.Transport).TLSClientConfig
	dialer := websocket.Dialer{TLSClientConfig: &tls.Config{RootCAs: trust.RootCAs}}
	socket, _, err := dialer.Dial(wsURL(server, player), http.Header{
		"Origin": {server.URL},
		"Cookie": {player.cookie.Name + "=" + player.cookie.Value},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	if ready := snapshot(t, socket, "WAITING"); ready.SelfID != player.id || ready.Code != player.code {
		t.Fatal("same-origin WSS did not restore the expected room session")
	}
}
