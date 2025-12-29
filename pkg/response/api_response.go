package response

import "github.com/gofiber/fiber/v2"

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

func Ok(data interface{}) APIResponse {
	return APIResponse{Success: true, Data: data}
}

func Err(msg string) APIResponse {
	return APIResponse{Success: false, Error: msg}
}

func Page(data interface{}, meta interface{}) APIResponse {
	return APIResponse{Success: true, Data: data, Meta: meta}
}

func MapError(c *fiber.Ctx, err error) error {
	switch err {
	case fiber.ErrUnauthorized:
		return c.Status(fiber.StatusUnauthorized).JSON(Err("unauthorized"))
	case fiber.ErrForbidden:
		return c.Status(fiber.StatusForbidden).JSON(Err("forbidden"))
	case fiber.ErrBadRequest:
		return c.Status(fiber.StatusBadRequest).JSON(Err("bad request"))
	case fiber.ErrConflict:
		return c.Status(fiber.StatusConflict).JSON(Err("conflict"))
	case fiber.ErrNotFound:
		return c.Status(fiber.StatusNotFound).JSON(Err("not found"))
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(Err("server error"))
	}
}
