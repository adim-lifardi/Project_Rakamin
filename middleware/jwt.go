package middleware

import (
	jwtpkg "project/pkg/jwt"
	"project/pkg/response"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func AuthRequired(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		auth := c.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(response.Err("missing token"))
		}
		claims, err := jwtpkg.ParseToken(secret, strings.TrimPrefix(auth, "Bearer "))
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(response.Err("invalid token"))
		}
		c.Locals("uid", claims.UID)
		c.Locals("adm", claims.Adm)
		return c.Next()
	}
}
