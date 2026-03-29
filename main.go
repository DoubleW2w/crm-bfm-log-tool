package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"

	"crm-bfm-log-tool/internal/handler"
	"crm-bfm-log-tool/internal/store"

	"github.com/gin-gonic/gin"
)

//go:embed web/dist/*
var staticFiles embed.FS

func main() {
	port := flag.Int("port", 8080, "HTTP server port")
	noBrowser := flag.Bool("no-browser", false, "Do not auto-open browser")
	flag.Parse()

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.RedirectTrailingSlash = false

	// CORS for development
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// API routes
	s := store.New()
	h := handler.New(s)
	h.RegisterRoutes(r)

	// Serve embedded frontend
	distFS, err := fs.Sub(staticFiles, "web/dist")
	if err != nil {
		log.Printf("Warning: frontend not embedded, run 'npm run build' in web/ first")
	} else {
		fileServer := http.FileServer(http.FS(distFS))
		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path
			// Strip leading /
			name := path[1:]
			if name == "" {
				name = "index.html"
			}
			// Check if file exists in embedded FS
			if f, err := distFS.Open(name); err == nil {
				f.Close()
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
			// SPA fallback: serve index.html
			c.Request.URL.Path = "/"
			fileServer.ServeHTTP(c.Writer, c.Request)
		})
	}

	addr := fmt.Sprintf(":%d", *port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", addr, err)
	}

	url := fmt.Sprintf("http://localhost:%d", *port)
	log.Printf("BFM Log Tool running at %s", url)

	if !*noBrowser {
		go openBrowser(url)
	}

	if err := r.RunListener(listener); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
