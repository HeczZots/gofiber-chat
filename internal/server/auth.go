package server

import (
	"fmt"
	"msg_streams/internal/middleware"
	"msg_streams/pkg/types"

	"github.com/gofiber/fiber/v2"
)

func (s *Server) login(c *fiber.Ctx) error {
	var req types.LoginRequest
	fmt.Println("received login request")
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}
	fmt.Println(req)
	if req.UserID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "User ID required"})
	}

	token, err := middleware.GenerateJWT(req.UserID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	return c.JSON(types.LoginResponse{Token: token, UserID: req.UserID})
}
