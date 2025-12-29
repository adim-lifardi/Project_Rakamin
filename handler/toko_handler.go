package handler

import (
	"github.com/gofiber/fiber/v2"

	"project/pkg/response"
	"project/services"
)

type TokoHandler struct{ UC *services.TokoUC }

func (h *TokoHandler) GetMyStore(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	t, err := h.UC.GetByUserID(c.Context(), uid)
	if err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok(t))
}

func (h *TokoHandler) UpdateMyStore(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	var in services.UpdateTokoReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	if err := h.UC.UpdateByUserID(c.Context(), uid, in); err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok("updated"))
}
