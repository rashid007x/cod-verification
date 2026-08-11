package fiber

import (
	"errors"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
)

// RequestLogger returns Fiber middleware that logs each request through
// logger, replacing Fiber's own logger.New() middleware so HTTP access
// logs share the same structured format as the rest of the application.
func RequestLogger(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()

		// Fiber's ErrorHandler (which turns a returned error into the
		// final status code) only runs in app.handler() after the whole
		// middleware chain returns — including this middleware's own
		// c.Next() call. So c.Response().StatusCode() is still whatever it
		// was before that mapping happens; the status must be derived from
		// err directly, mirroring fiber.DefaultErrorHandler's own logic.
		status := c.Response().StatusCode()
		if err != nil {
			status = fiber.StatusInternalServerError
			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) {
				status = fiberErr.Code
			}
		}

		attrs := []any{
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Int("status", status),
			slog.Duration("latency", time.Since(start)),
			slog.String("ip", c.IP()),
		}
		if err != nil {
			attrs = append(attrs, slog.Any("error", err))
		}

		switch {
		case status >= fiber.StatusInternalServerError:
			logger.Error("request", attrs...)
		case status >= fiber.StatusBadRequest:
			logger.Warn("request", attrs...)
		default:
			logger.Info("request", attrs...)
		}

		return err
	}
}
