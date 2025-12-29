package middleware

import (
	"project/pkg/response"

	"github.com/gofiber/fiber/v2"
)

func AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if adm, ok := c.Locals("adm").(bool); !ok || !adm {
			return c.Status(fiber.StatusForbidden).JSON(response.Err("admin only"))
		}
		return c.Next()
	}
}
