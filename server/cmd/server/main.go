package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"digital-card-companion/server/internal/room"
	"digital-card-companion/server/internal/transport"
	"github.com/gin-gonic/gin"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	value, err := strconv.Atoi(port)
	if err != nil || value < 1 || value > 65535 {
		log.Fatal("PORT must be between 1 and 65535")
	}
	environment := os.Getenv("APP_ENV")
	if environment != "" && environment != "development" && environment != "production" {
		log.Fatal("APP_ENV must be development or production")
	}
	production := environment == "production"
	origin := os.Getenv("PUBLIC_ORIGIN")
	staticDir := os.Getenv("STATIC_DIR")
	if production {
		if origin == "" {
			origin = os.Getenv("RENDER_EXTERNAL_URL")
		}
		if staticDir == "" {
			staticDir = "web/dist"
		}
	} else if origin == "" {
		origin = "http://127.0.0.1:5173"
	}
	idleTTL := time.Duration(0)
	if raw := os.Getenv("ROOM_IDLE_TTL"); raw != "" {
		idleTTL, err = time.ParseDuration(raw)
		if err != nil || idleTTL <= 0 {
			log.Fatal("ROOM_IDLE_TTL must be a positive duration")
		}
	}
	gin.SetMode(gin.ReleaseMode)
	manager := room.NewManager(room.Config{IdleTTL: idleTTL})
	handler, err := transport.New(manager, transport.Config{PublicOrigin: origin, Production: production, StaticDir: staticDir})
	if err != nil {
		log.Fatal(err)
	}
	addr := net.JoinHostPort("0.0.0.0", strconv.Itoa(value))
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		manager.Close()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if server.Shutdown(shutdown) != nil {
			_ = server.Close()
		}
	}()
	log.Printf("listening on %s", addr)
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-stopped
}
