package transport

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"digital-card-companion/server/internal/room"
	"github.com/gin-gonic/gin"
)

func validateStaticDir(dir string) error {
	info, err := os.Stat(filepath.Join(dir, "index.html"))
	if err != nil {
		return fmt.Errorf("load frontend index: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("frontend index must be a regular file")
	}
	assets, err := os.Stat(filepath.Join(dir, "assets"))
	if err != nil {
		return fmt.Errorf("load frontend assets: %w", err)
	}
	if !assets.IsDir() {
		return fmt.Errorf("frontend assets must be a directory")
	}
	return nil
}

func serveFrontend(router *gin.Engine, dir string) {
	router.Static("/assets", filepath.Join(dir, "assets"))

	serveIndex := func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		http.ServeFile(c.Writer, c.Request, filepath.Join(dir, "index.html"))
	}
	serveRoom := func(c *gin.Context) {
		if !room.ValidCode(c.Param("code")) {
			c.Status(http.StatusNotFound)
			return
		}
		serveIndex(c)
	}
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		router.Handle(method, "/", serveIndex)
		router.Handle(method, "/room/:code", serveRoom)
		router.Handle(method, "/room/:code/", serveRoom)
	}
}
