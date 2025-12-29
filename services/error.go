package services

import "github.com/gofiber/fiber/v2"

func fiberErrUnauthorized() error { return fiber.ErrUnauthorized }
func fiberErrForbidden() error    { return fiber.ErrForbidden }
func fiberErrConflict() error     { return fiber.ErrConflict }
func fiberErrBadRequest() error   { return fiber.ErrBadRequest }
func fiberErrNotFound() error     { return fiber.ErrNotFound }
