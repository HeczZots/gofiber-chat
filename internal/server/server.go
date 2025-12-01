package server

import (
	"fmt"
	"log"
	"msg_streams/pkg/types"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/websocket/v2"
)

const defaultPort = "8081"

type Server struct {
	queue   types.QueueI
	subject string
	fiber   *fiber.App
	port    string
}

func New(port string, streamSubject string, queue types.QueueI) *Server {
	if port == "" {
		port = defaultPort
	}
	return &Server{
		queue:   queue,
		subject: streamSubject,
		port:    port,
	}
}

func (s *Server) Start() {
	err := s.initHandlers()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Server starting on %s, stream subject: %s", s.port, s.subject)
	log.Fatal(s.fiber.Listen(fmt.Sprintf(":%s", s.port)))
}

func (s *Server) initHandlers() error {
	s.fiber = fiber.New()
	s.fiber.Use(cors.New())
	s.fiber.Post("/login", s.login)
	s.fiber.Get("/ws", websocket.New(s.handleWebSocket))
	return nil
}
