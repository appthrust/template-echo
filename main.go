package main

import (
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
)

func status(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]any{"service": "echo", "databaseConfigured": os.Getenv("DATABASE_URL") != ""})
}

func main() {
	e := echo.New()
	e.GET("/", status)
	e.GET("/healthz", status)
	e.Logger.Fatal(e.Start(":8080"))
}
