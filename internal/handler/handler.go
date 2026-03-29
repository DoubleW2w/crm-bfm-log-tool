package handler

import (
	"net/http"
	"strconv"

	"crm-bfm-log-tool/internal/parser"
	"crm-bfm-log-tool/internal/store"

	"github.com/gin-gonic/gin"
)

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	store *store.LogStore
}

// New creates a new Handler.
func New(s *store.LogStore) *Handler {
	return &Handler{store: s}
}

// RegisterRoutes registers all API routes on the given engine.
func (h *Handler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.POST("/upload", h.Upload)
		api.GET("/stats", h.GetStats)
		api.GET("/logs", h.GetLogs)
		api.GET("/tracks", h.GetTrackGroups)
		api.GET("/tracks/:id", h.GetTrackEntries)
		api.GET("/tracks/:id/flow", h.GetFlow)
		api.GET("/methods", h.GetMethods)
		api.GET("/methods/:name", h.GetMethodEntries)
		api.GET("/errors", h.GetErrors)
	}
}

// Upload handles log file upload and parsing.
func (h *Handler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file provided"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open file"})
		return
	}
	defer src.Close()

	entries, stats, err := parser.Parse(src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Parse error: " + err.Error()})
		return
	}

	h.store.Load(entries, stats)

	stats.TrackCount = len(h.store.GetTrackGroups())
	stats.MethodCount = len(h.store.GetMethods())

	c.JSON(http.StatusOK, gin.H{
		"stats":   stats,
		"message": "File parsed successfully",
	})
}

// GetStats returns overall statistics.
func (h *Handler) GetStats(c *gin.Context) {
	stats := h.store.GetStats()
	c.JSON(http.StatusOK, stats)
}

// GetLogs returns paginated log entries.
func (h *Handler) GetLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "50"))
	level := c.Query("level")
	search := c.Query("search")

	result := h.store.GetLogs(page, pageSize, level, search)
	c.JSON(http.StatusOK, result)
}

// GetTrackGroups returns all track groups.
func (h *Handler) GetTrackGroups(c *gin.Context) {
	groups := h.store.GetTrackGroups()
	c.JSON(http.StatusOK, groups)
}

// GetTrackEntries returns entries for a specific track group.
func (h *Handler) GetTrackEntries(c *gin.Context) {
	groupID := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "50"))

	result := h.store.GetTrackEntries(groupID, page, pageSize)
	c.JSON(http.StatusOK, result)
}

// GetMethods returns all tracked methods.
func (h *Handler) GetMethods(c *gin.Context) {
	methods := h.store.GetMethods()
	c.JSON(http.StatusOK, methods)
}

// GetMethodEntries returns entries for a specific method.
func (h *Handler) GetMethodEntries(c *gin.Context) {
	name := c.Param("name")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "50"))

	result := h.store.GetMethodEntries(name, page, pageSize)
	c.JSON(http.StatusOK, result)
}

// GetErrors returns paginated error/warn entries.
func (h *Handler) GetErrors(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "50"))

	result := h.store.GetErrors(page, pageSize)
	c.JSON(http.StatusOK, result)
}

// GetFlow returns the execution flow tree for a specific track group.
func (h *Handler) GetFlow(c *gin.Context) {
	groupID := c.Param("id")
	result := h.store.GetFlow(groupID)
	if result == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Track group not found"})
		return
	}
	c.JSON(http.StatusOK, result)
}
