package handler

import (
	"github.com/gofiber/fiber/v2"

	"project/pkg/response"
	"project/services"
)

type UserHandler struct{ UC *services.UserUc }

func (h *UserHandler) GetMe(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	u, err := h.UC.GetMe(c.Context(), uid)
	if err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok(u))
}

func (h *UserHandler) UpdateMe(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	var in services.UpdateUserReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	if err := h.UC.UpdateMe(c.Context(), uid, in); err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok("updated"))
}
