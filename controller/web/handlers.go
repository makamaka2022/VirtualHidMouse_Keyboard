package web

import (
	"keyboard-controller/keyboard"
	"keyboard-controller/mouse"
	"net/http"

	"github.com/gin-gonic/gin"
)

type KeyboardPressRequest struct {
	Key      string `json:"key" binding:"required"`
	Modifier string `json:"modifier"`
}

type MouseMoveRequest struct {
	X int8 `json:"x" binding:"required"`
	Y int8 `json:"y" binding:"required"`
}

type MouseClickRequest struct {
	Button string `json:"button" binding:"required"`
}

type MouseScrollRequest struct {
	Delta int8 `json:"delta" binding:"required"`
}

func (s *Server) SetupRoutes(r *gin.Engine) {
	r.GET("/api/status", s.handleStatus)

	r.POST("/api/keyboard/press", s.handleKeyboardPress)
	r.POST("/api/keyboard/release", s.handleKeyboardRelease)
	r.POST("/api/keyboard/stroke", s.handleKeyboardStroke)
	r.POST("/api/keyboard/type", s.handleKeyboardType)
	r.POST("/api/keyboard/release-all", s.handleKeyboardReleaseAll)

	r.POST("/api/mouse/move", s.handleMouseMove)
	r.POST("/api/mouse/click", s.handleMouseClick)
	r.POST("/api/mouse/press-button", s.handleMousePressButton)
	r.POST("/api/mouse/release-button", s.handleMouseReleaseButton)
	r.POST("/api/mouse/scroll", s.handleMouseScroll)

	r.GET("/ws", s.handleWebSocket)

	r.StaticFile("/", "./web/index.html")
	r.Static("/static", "./web")
}

func (s *Server) handleStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":   "connected",
		"port":     s.GetPortName(),
		"platform": "web",
	})
}

func (s *Server) handleKeyboardPress(c *gin.Context) {
	var req KeyboardPressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	key := stringToKeyCode(req.Key)
	modifier := stringToKeyModifier(req.Modifier)

	if key == keyboard.KeyReserved {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid key"})
		return
	}

	if err := s.GetController().SendKeyPress(key, modifier); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Key pressed"})
}

func (s *Server) handleKeyboardRelease(c *gin.Context) {
	var req KeyboardPressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	key := stringToKeyCode(req.Key)
	modifier := stringToKeyModifier(req.Modifier)

	if key == keyboard.KeyReserved {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid key"})
		return
	}

	if err := s.GetController().SendKeyRelease(key, modifier); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Key released"})
}

func (s *Server) handleKeyboardStroke(c *gin.Context) {
	var req KeyboardPressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	key := stringToKeyCode(req.Key)
	modifier := stringToKeyModifier(req.Modifier)

	if key == keyboard.KeyReserved {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid key"})
		return
	}

	if err := s.GetController().SendKeyStroke(key, modifier); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Key stroke"})
}

func (s *Server) handleKeyboardType(c *gin.Context) {
	var req struct {
		Text string `json:"text" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.GetController().SendTypeString(req.Text); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Text typed"})
}

func (s *Server) handleKeyboardReleaseAll(c *gin.Context) {
	if err := s.GetController().SendReleaseAll(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "All keys released"})
}

func (s *Server) handleMouseMove(c *gin.Context) {
	var req MouseMoveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.GetController().SendMouseMove(req.X, req.Y); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mouse moved"})
}

func (s *Server) handleMouseClick(c *gin.Context) {
	var req MouseClickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	button := stringToMouseButton(req.Button)
	if button == mouse.ButtonNone {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid button"})
		return
	}

	if err := s.GetController().SendMouseClick(button); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mouse clicked"})
}

func (s *Server) handleMousePressButton(c *gin.Context) {
	var req MouseClickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	button := stringToMouseButton(req.Button)
	if button == mouse.ButtonNone {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid button"})
		return
	}

	if err := s.GetController().SendMousePress(button); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mouse button pressed"})
}

func (s *Server) handleMouseReleaseButton(c *gin.Context) {
	var req MouseClickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	button := stringToMouseButton(req.Button)
	if button == mouse.ButtonNone {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid button"})
		return
	}

	if err := s.GetController().SendMouseRelease(button); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mouse button released"})
}

func (s *Server) handleMouseScroll(c *gin.Context) {
	var req MouseScrollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.GetController().SendMouseScroll(req.Delta); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mouse scrolled"})
}
