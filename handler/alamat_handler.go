package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"project/pkg/pagination"
	"project/pkg/response"
	"project/repository"
	"project/services"
)

type AlamatHandler struct {
	UC   *services.AlamatUC
	Repo repository.AlamatRepo
}

func (h *AlamatHandler) List(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	page, limit := pagination.Normalize(c.QueryInt("page", 1), c.QueryInt("limit", 10))
	q := c.Query("q")
	items, meta, err := h.UC.List(c.Context(), uid, page, limit, q)
	if err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Page(items, meta))
}

func (h *AlamatHandler) Create(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	var in services.CreateAlamatReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	if err := h.UC.Create(c.Context(), uid, in); err != nil {
		return response.MapError(c, err)
	}
	return c.Status(201).JSON(response.Ok("created"))
}

func (h *AlamatHandler) Update(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	owner, err := h.Repo.GetOwner(c.Context(), uint(id))
	if err != nil {
		return response.MapError(c, err)
	}
	if owner != uid {
		return c.Status(fiber.StatusForbidden).JSON(response.Err("forbidden"))
	}
	var in services.UpdateAlamatReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	if err := h.UC.Update(c.Context(), uint(id), in); err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok("updated"))
}

func (h *AlamatHandler) Delete(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	owner, err := h.Repo.GetOwner(c.Context(), uint(id))
	if err != nil {
		return response.MapError(c, err)
	}
	if owner != uid {
		return c.Status(fiber.StatusForbidden).JSON(response.Err("forbidden"))
	}
	if err := h.UC.Delete(c.Context(), uint(id)); err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok("deleted"))
}
