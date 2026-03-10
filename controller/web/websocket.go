package web

import (
	"encoding/json"
	"keyboard-controller/keyboard"
	"keyboard-controller/mouse"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WSMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

func (s *Server) handleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	log.Println("WebSocket client connected")

	for {
		var msg WSMessage
		if err := conn.ReadJSON(&msg); err != nil {
			log.Printf("WebSocket read error: %v", err)
			break
		}

		if err := s.handleWSMessage(conn, &msg); err != nil {
			log.Printf("WebSocket message handling error: %v", err)
			conn.WriteJSON(map[string]interface{}{
				"type":    "error",
				"message": err.Error(),
			})
		}
	}

	log.Println("WebSocket client disconnected")
}

func (s *Server) handleWSMessage(conn *websocket.Conn, msg *WSMessage) error {
	switch msg.Type {
	case "keyboard.press":
		return s.handleWSKeyboardPress(conn, msg.Payload)
	case "keyboard.release":
		return s.handleWSKeyboardRelease(conn, msg.Payload)
	case "keyboard.stroke":
		return s.handleWSKeyboardStroke(conn, msg.Payload)
	case "keyboard.type":
		return s.handleWSKeyboardType(conn, msg.Payload)
	case "keyboard.release-all":
		return s.handleWSKeyboardReleaseAll(conn)
	case "mouse.move":
		return s.handleWSMouseMove(conn, msg.Payload)
	case "mouse.click":
		return s.handleWSMouseClick(conn, msg.Payload)
	case "mouse.press-button":
		return s.handleWSMousePressButton(conn, msg.Payload)
	case "mouse.release-button":
		return s.handleWSMouseReleaseButton(conn, msg.Payload)
	case "mouse.scroll":
		return s.handleWSMouseScroll(conn, msg.Payload)
	default:
		return conn.WriteJSON(map[string]interface{}{
			"type":    "error",
			"message": "Unknown message type",
		})
	}
}

func (s *Server) handleWSKeyboardPress(conn *websocket.Conn, payload interface{}) error {
	var req KeyboardPressRequest
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}

	key := stringToKeyCode(req.Key)
	modifier := stringToKeyModifier(req.Modifier)

	if key == keyboard.KeyReserved {
		return conn.WriteJSON(map[string]interface{}{
			"type":    "error",
			"message": "Invalid key",
		})
	}

	if err := s.GetController().SendKeyPress(key, modifier); err != nil {
		return err
	}

	return conn.WriteJSON(map[string]interface{}{
		"type":    "success",
		"message": "Key pressed",
	})
}

func (s *Server) handleWSKeyboardRelease(conn *websocket.Conn, payload interface{}) error {
	var req KeyboardPressRequest
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}

	key := stringToKeyCode(req.Key)
	modifier := stringToKeyModifier(req.Modifier)

	if key == keyboard.KeyReserved {
		return conn.WriteJSON(map[string]interface{}{
			"type":    "error",
			"message": "Invalid key",
		})
	}

	if err := s.GetController().SendKeyRelease(key, modifier); err != nil {
		return err
	}

	return conn.WriteJSON(map[string]interface{}{
		"type":    "success",
		"message": "Key released",
	})
}

func (s *Server) handleWSKeyboardStroke(conn *websocket.Conn, payload interface{}) error {
	var req KeyboardPressRequest
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}

	key := stringToKeyCode(req.Key)
	modifier := stringToKeyModifier(req.Modifier)

	if key == keyboard.KeyReserved {
		return conn.WriteJSON(map[string]interface{}{
			"type":    "error",
			"message": "Invalid key",
		})
	}

	if err := s.GetController().SendKeyStroke(key, modifier); err != nil {
		return err
	}

	return conn.WriteJSON(map[string]interface{}{
		"type":    "success",
		"message": "Key stroke",
	})
}

func (s *Server) handleWSKeyboardType(conn *websocket.Conn, payload interface{}) error {
	var req struct {
		Text string `json:"text"`
	}
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}

	if err := s.GetController().SendTypeString(req.Text); err != nil {
		return err
	}

	return conn.WriteJSON(map[string]interface{}{
		"type":    "success",
		"message": "Text typed",
	})
}

func (s *Server) handleWSKeyboardReleaseAll(conn *websocket.Conn) error {
	if err := s.GetController().SendReleaseAll(); err != nil {
		return err
	}

	return conn.WriteJSON(map[string]interface{}{
		"type":    "success",
		"message": "All keys released",
	})
}

func (s *Server) handleWSMouseMove(conn *websocket.Conn, payload interface{}) error {
	var req MouseMoveRequest
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}

	if err := s.GetController().SendMouseMove(req.X, req.Y); err != nil {
		return err
	}

	return conn.WriteJSON(map[string]interface{}{
		"type":    "success",
		"message": "Mouse moved",
	})
}

func (s *Server) handleWSMouseClick(conn *websocket.Conn, payload interface{}) error {
	var req MouseClickRequest
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}

	button := stringToMouseButton(req.Button)
	if button == mouse.ButtonNone {
		return conn.WriteJSON(map[string]interface{}{
			"type":    "error",
			"message": "Invalid button",
		})
	}

	if err := s.GetController().SendMouseClick(button); err != nil {
		return err
	}

	return conn.WriteJSON(map[string]interface{}{
		"type":    "success",
		"message": "Mouse clicked",
	})
}

func (s *Server) handleWSMousePressButton(conn *websocket.Conn, payload interface{}) error {
	var req MouseClickRequest
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}

	button := stringToMouseButton(req.Button)
	if button == mouse.ButtonNone {
		return conn.WriteJSON(map[string]interface{}{
			"type":    "error",
			"message": "Invalid button",
		})
	}

	if err := s.GetController().SendMousePress(button); err != nil {
		return err
	}

	return conn.WriteJSON(map[string]interface{}{
		"type":    "success",
		"message": "Mouse button pressed",
	})
}

func (s *Server) handleWSMouseReleaseButton(conn *websocket.Conn, payload interface{}) error {
	var req MouseClickRequest
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}

	button := stringToMouseButton(req.Button)
	if button == mouse.ButtonNone {
		return conn.WriteJSON(map[string]interface{}{
			"type":    "error",
			"message": "Invalid button",
		})
	}

	if err := s.GetController().SendMouseRelease(button); err != nil {
		return err
	}

	return conn.WriteJSON(map[string]interface{}{
		"type":    "success",
		"message": "Mouse button released",
	})
}

func (s *Server) handleWSMouseScroll(conn *websocket.Conn, payload interface{}) error {
	var req MouseScrollRequest
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}

	if err := s.GetController().SendMouseScroll(req.Delta); err != nil {
		return err
	}

	return conn.WriteJSON(map[string]interface{}{
		"type":    "success",
		"message": "Mouse scrolled",
	})
}
