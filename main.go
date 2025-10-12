package main

import (
	"log"
	"net/http"
	"shoppinglist-backend/db"
	"shoppinglist-backend/sdk"

	_ "github.com/go-sql-driver/mysql"
	"github.com/labstack/echo/v4"
)

func main() {
	db.InitDB()
	log.Println("Successfully connected to database")

	sdk.SetUpLogger()

	e := echo.New()

	e.GET("/", func(c echo.Context) error {

		return c.JSON(http.StatusOK, map[string]string{
			"message": "hello world",
		})
	})

	e.Logger.Fatal(e.Start(":8080"))
}
