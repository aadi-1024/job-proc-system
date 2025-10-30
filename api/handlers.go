package main

import (
	"errors"
	db "job-proc-db"
	models "job-proc-models"
	mq "job-proc-mq"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func JobsPost(db db.Db, mq mq.Mq) echo.HandlerFunc {
	return func(c echo.Context) error {
		job := models.Job{}

		if err := c.Bind(&job); err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"message": err.Error()})
		}

		job.Id = 0
		job.Status = "pending"

		res, err := db.CreateJob(&job)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"message": err.Error()})
		}

		if err := mq.PutJob(job); err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"message": err.Error()})
		}

		return c.JSON(http.StatusCreated, echo.Map{"message": "successful", "data": res})
	}
}

func JobGet(db db.Db) echo.HandlerFunc {
	return func(c echo.Context) error {
		idRaw := c.Param("id")
		id, err := strconv.Atoi(idRaw)
		if err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"message": "invalid id"})
		}

		job, err := db.ReadJob(id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, echo.Map{"message": "invalid id"})
		} else if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"message": err.Error()})
		}

		return c.JSON(http.StatusOK, echo.Map{"message": "successful", "data": job})
	}
}
