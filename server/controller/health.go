package controller

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/monetr/monetr/server/build"
)

func (c *Controller) handleHealth(ctx *echo.Context) error {
	status := http.StatusOK
	err := c.DB.PingContext(ctx.Request().Context())
	if err != nil {
		c.getLog(ctx).
			WarnContext(c.getContext(ctx), "failed to ping database", "err", err)
		status = http.StatusInternalServerError
	}

	result := map[string]any{
		"dbHealthy":  err == nil,
		"apiHealthy": true,
		"revision":   build.Revision,
		"buildTime":  build.BuildTime,
		"serverTime": c.Clock.Now().UTC(),
	}

	if build.Release != "" {
		result["release"] = build.Release
	} else {
		result["release"] = nil
	}

	return ctx.JSON(status, result)
}
