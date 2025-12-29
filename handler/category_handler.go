package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"project/pkg/pagination"
	"project/pkg/response"
	"project/services"
)

type CategoryHandler struct{ UC *services.CategoryUC }

func (h *CategoryHandler) Create(c *fiber.Ctx) error {
	var in services.CreateCategoryReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	if err := h.UC.Create(c.Context(), in); err != nil {
		return response.MapError(c, err)
	}
	return c.Status(201).JSON(response.Ok("created"))
}

func (h *CategoryHandler) List(c *fiber.Ctx) error {
	page, limit := pagination.Normalize(c.QueryInt("page", 1), c.QueryInt("limit", 10))
	q := c.Query("q")
	items, meta, err := h.UC.List(c.Context(), page, limit, q)
	if err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Page(items, meta))
}

func (h *CategoryHandler) Update(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var in services.UpdateCategoryReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	if err := h.UC.Update(c.Context(), uint(id), in); err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok("updated"))
}

func (h *CategoryHandler) Delete(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	if err := h.UC.Delete(c.Context(), uint(id)); err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok("deleted"))
}
