package web

import (
	"fmt"
	"keyboard-controller/hid"
	"sync"
)

type Server struct {
	controller *hid.Controller
	portName   string
	mu         sync.RWMutex
}

func NewServer(portName string) (*Server, error) {
	controller := hid.NewController()
	if err := controller.Connect(portName); err != nil {
		return nil, fmt.Errorf("failed to connect to device: %w", err)
	}

	return &Server{
		controller: controller,
		portName:   portName,
	}, nil
}

func (s *Server) GetController() *hid.Controller {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.controller
}

func (s *Server) GetPortName() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.portName
}

func (s *Server) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.controller.Disconnect()
	return nil
}
