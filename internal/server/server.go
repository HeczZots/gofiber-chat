package server

import (
	"fmt"
	"log"
	"msg_streams/pkg/types"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/websocket/v2"
)

const defaultPort = ":8081"

type Server struct {
	queue   types.QueueI
	subject string
	fiber   *fiber.App
	port    string
}

func New(streamSubject string, queue types.QueueI) *Server {
	return &Server{
		queue:   queue,
		subject: streamSubject,
	}
}

func (s *Server) Start() {
	err := s.initHandlers()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Server starting on %s, stream subject: %s", s.port, s.subject)
	log.Fatal(s.fiber.Listen(s.port))
}

func (s *Server) initHandlers() error {
	s.fiber = fiber.New()
	s.fiber.Use(cors.New())
	s.fiber.Post("/login", s.login)
	s.fiber.Get("/ws", websocket.New(s.handleWebSocket))
	port := defaultPort
	if portEnv := os.Getenv("PORT"); portEnv != "" {
		port = fmt.Sprintf(":%s", portEnv)
	}
	s.port = port
	return nil
}
