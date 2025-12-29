package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"project/pkg/pagination"
	"project/pkg/response"
	"project/services"
	"project/storage"
)

type ProdukHandler struct {
	UC      *services.ProdukUC
	Storage *storage.FileStorage
}

func (h *ProdukHandler) Create(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	var in services.CreateProdukReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	if err := h.UC.CreateForUserStore(c.Context(), uid, in); err != nil {
		return response.MapError(c, err)
	}
	return c.Status(201).JSON(response.Ok("created"))
}

func (h *ProdukHandler) Update(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	var in services.UpdateProdukReq
	if err := c.BodyParser(&in); err != nil {
		return c.Status(400).JSON(response.Err("bad request"))
	}
	if err := h.UC.Update(c.Context(), uid, uint(id), in); err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok("updated"))
}

func (h *ProdukHandler) Delete(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	if err := h.UC.Delete(c.Context(), uid, uint(id)); err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok("deleted"))
}

func (h *ProdukHandler) UploadFoto(c *fiber.Ctx) error {
	uid := c.Locals("uid").(uint)
	id, _ := strconv.Atoi(c.Params("id"))
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(400).JSON(response.Err("file required"))
	}
	path, err := h.Storage.Save(file)
	if err != nil {
		return c.Status(500).JSON(response.Err("upload failed"))
	}
	if err := h.UC.AddPhoto(c.Context(), uid, uint(id), path); err != nil {
		return response.MapError(c, err)
	}
	return c.Status(201).JSON(response.Ok(fiber.Map{"url": path}))
}

func (h *ProdukHandler) Get(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	p, err := h.UC.Get(c.Context(), uint(id))
	if err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Ok(p))
}

func (h *ProdukHandler) List(c *fiber.Ctx) error {
	page, limit := pagination.Normalize(c.QueryInt("page", 1), c.QueryInt("limit", 10))
	q := c.Query("q")
	catID := c.QueryInt("category_id", 0)
	min := c.Query("min_price")
	max := c.Query("max_price")
	items, meta, err := h.UC.List(c.Context(), page, limit, q, catID, min, max)
	if err != nil {
		return response.MapError(c, err)
	}
	return c.JSON(response.Page(items, meta))
}
