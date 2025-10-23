package routers

import (
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"library/pkg/controllers"
)

type ApiRouter interface {
	ApiRoutes(controller controllers.LibraryController)
	Engine() interface{}
}

type router struct {
	router *echo.Echo
}

func (engine *router) Engine() interface{} {
	return engine.router
}

func (engine *router) ApiRoutes(controller controllers.LibraryController) {
	apiRouter := engine.router
	//get all books
	apiRouter.GET("/", controller.List)

	// Get the total count of books
	apiRouter.PUT("/:id", controller.Update)
	// Retrieve details of a specific book by ID
	apiRouter.GET("/:id", controller.GetByID)
	// Create a new book
	apiRouter.POST("/", controller.Create)
	//delete books by their id
	apiRouter.DELETE("/:id", controller.Delete)
}

func New(app *echo.Echo) ApiRouter {
	app.Use(echoMiddleware.Logger())
	return &router{
		router: app,
	}
}
