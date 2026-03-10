package serial

import (
	"fmt"
	"os"
	"time"
)

type Port struct {
	file *os.File
	name string
}

type Config struct {
	PortName     string
	BaudRate     int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func Open(config Config) (*Port, error) {
	file, err := os.OpenFile(config.PortName, os.O_RDWR|os.O_SYNC, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open serial port %s: %w", config.PortName, err)
	}

	return &Port{file: file, name: config.PortName}, nil
}

func (p *Port) Close() error {
	if p.file != nil {
		return p.file.Close()
	}
	return nil
}

func (p *Port) Write(data []byte) (int, error) {
	if p.file == nil {
		return 0, fmt.Errorf("port not open")
	}

	n, err := p.file.Write(data)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func (p *Port) Read(buf []byte) (int, error) {
	if p.file == nil {
		return 0, fmt.Errorf("port not open")
	}

	n, err := p.file.Read(buf)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func (p *Port) Flush() error {
	return nil
}
