package main

import (
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"library/pkg/config"
	"library/pkg/controllers"
	"library/pkg/data/repositories"
	"library/pkg/database"
	"library/pkg/routers"
	"library/pkg/services"
	"log"
	"os"
)

var (
	app    = echo.New()
	cfg    = config.New()
	db     = database.New()
	router = routers.New(app)
)

func init() {
	cfg.LoadEnv()
	db.SetConfig(cfg.DBConfig())
	db.Connect()

}

func main() {
	dbHandler := db.Engine().(*gorm.DB)

	validate := validator.New()
	libraryRepository := repositories.NewLibraryRepository(dbHandler)
	libraryServices := services.NewLibraryServices(libraryRepository)
	libraryController := controllers.NewLibraryController(validate, libraryServices)
	router.ApiRoutes(libraryController)

	serverAddr := cfg.ServerAddr()
	log.Println("Server started at addr:", serverAddr)
	if err := app.Start(serverAddr); err != nil {
		log.Println("failed to start server:", err)
		os.Exit(1)
	}

}
