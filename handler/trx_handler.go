package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"project/pkg/pagination"
	"project/pkg/response"
	"project/services"
)

type TrxHandler struct{ UC *services.TrxUC }

func (h *TrxHandler) Checkout(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	var in services.CheckoutReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	out, err := h.UC.Checkout(c.Context(), uid, in)
	if err != nil {
		return response.MapError(c, err)
	}
	return c.Status(201).JSON(response.Ok(out))
}

func (h *TrxHandler) List(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	page, limit := pagination.Normalize(c.QueryInt("page", 1), c.QueryInt("limit", 10))
	status := c.Query("status")
	items, meta, err := h.UC.ListByUser(c.Context(), uid, page, limit, status)
	if err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Page(items, meta))
}

func (h *TrxHandler) Get(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	t, err := h.UC.GetOwned(c.Context(), uid, uint(id))
	if err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok(t))
}
