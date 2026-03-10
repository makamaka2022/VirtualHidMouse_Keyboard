package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"keyboard-controller/web"

	"github.com/gin-gonic/gin"
)

func main() {
	port := flag.String("port", "8080", "Web server port")
	comPort := flag.String("com", "COM4", "COM port for device connection")
	flag.Parse()

	if *comPort == "" {
		fmt.Println("Error: COM port is required")
		flag.Usage()
		os.Exit(1)
	}

	server, err := web.NewServer(*comPort)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}
	defer server.Close()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	server.SetupRoutes(r)

	addr := fmt.Sprintf("0.0.0.0:%s", *port)
	log.Printf("Starting web server on %s", addr)
	log.Printf("Connected to device on %s", *comPort)
	log.Printf("Open http://localhost%s in your browser", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
