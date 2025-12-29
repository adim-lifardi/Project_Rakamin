package handler

import (
	"github.com/gofiber/fiber/v2"

	"project/pkg/response"
	"project/services"
)

type AuthHandler struct{ UC *services.AuthUC }

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var in services.RegisterReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	out, err := h.UC.Register(c.Context(), in)
	if err != nil {
		return response.MapError(c, err)
	}
	return c.Status(201).JSON(response.Ok(out))
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var in services.LoginReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	out, err := h.UC.Login(c.Context(), in)
	if err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok(out))
}
