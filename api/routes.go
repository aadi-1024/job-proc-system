package main

import "github.com/labstack/echo/v4"

func setupRoutes(e *echo.Echo, cfg *Config) {
	jobs := e.Group("/jobs")

	jobs.POST("", JobsPost(cfg.Db, cfg.Queue))
	jobs.GET("/:id", JobGet(cfg.Db))
}
