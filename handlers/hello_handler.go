package handlers

import (
	"meme-gen-be/services"

	"github.com/gofiber/fiber/v2"
)

type HelloHandler struct {
	helloService *services.HelloService
}

// NewHelloHandler creates a new instance of HelloHandler
func NewHelloHandler(helloService *services.HelloService) *HelloHandler {
	return &HelloHandler{
		helloService: helloService,
	}
}

// GetHello handles GET /hello requests
// @Summary      Get hello message
// @Description  Returns a simple hello world message
// @Tags         hello
// @Accept       json
// @Produce      plain
// @Success      200  {string}  string  "hello world"
// @Router       /hello [get]
func (h *HelloHandler) GetHello(c *fiber.Ctx) error {
	message := h.helloService.GetHelloMessage()
	return c.SendString(message)
}

