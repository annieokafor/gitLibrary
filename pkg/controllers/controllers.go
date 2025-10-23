package controllers

import (
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"library/pkg/common"
	"library/pkg/data/dtos"
	"library/pkg/services"
	"log"
	"net/http"
)

type LibraryController interface {
	List(echo.Context) error
	Create(echo.Context) error
	Update(echo.Context) error
	GetByID(echo.Context) error
	Delete(echo.Context) error
}

type libraryController struct {
	validator      *validator.Validate
	libraryService services.LibraryService
}

func (l *libraryController) List(ctx echo.Context) error {

	apiResponse := common.NewApiResponse()
	var bookDomains, err = l.libraryService.List()
	if err != nil {
		apiResponse.Success = false
		apiResponse.Errors = []string{err.Error()}

		return ctx.JSON(http.StatusBadRequest, apiResponse)
	}
	apiResponse.Data = bookDomains
	apiResponse.Message = "books retrieved"

	return ctx.JSON(http.StatusOK, apiResponse)
}

func (l *libraryController) Create(ctx echo.Context) error {
	apiResponse := common.NewApiResponse()
	dto := new(dtos.BookDto)
	if err := ctx.Bind(dto); err != nil {
		apiResponse.Success = false
		apiResponse.Errors = []string{err.Error()}

		return ctx.JSON(http.StatusBadRequest, apiResponse)
	}

	if err := l.validator.Struct(dto); err != nil {
		apiResponse.Success = false
		apiResponse.Errors = []string{err.Error()}

		return ctx.JSON(http.StatusBadRequest, apiResponse)
	}

	log.Println("book creation dto:", dto)

	bookDomain, err := l.libraryService.Create(dto)
	if err != nil {
		apiResponse.Success = false
		apiResponse.Errors = []string{err.Error()}

		return ctx.JSON(http.StatusBadRequest, apiResponse)
	}
	apiResponse.Data = bookDomain
	apiResponse.Message = "Books created successfully"

	return ctx.JSON(http.StatusCreated, apiResponse)
}

func (l *libraryController) Update(ctx echo.Context) error {
	apiResponse := common.NewApiResponse()
	dto := new(dtos.BookDto)
	if err := ctx.Bind(dto); err != nil {
		apiResponse.Success = false
		apiResponse.Errors = []string{err.Error()}

		return ctx.JSON(http.StatusBadRequest, apiResponse)
	}

	if err := l.validator.Struct(dto); err != nil {
		apiResponse.Success = false
		apiResponse.Errors = []string{err.Error()}

		return ctx.JSON(http.StatusBadRequest, apiResponse)
	}

	log.Println("Transfer funds dto:", dto)

	BookDomain, err := l.libraryService.Create(dto)
	if err != nil {
		apiResponse.Success = false
		apiResponse.Errors = []string{err.Error()}

		return ctx.JSON(http.StatusBadRequest, apiResponse)
	}

	apiResponse.Data = BookDomain
	apiResponse.Message = "Funds transferred successfully"

	return ctx.JSON(http.StatusCreated, apiResponse)
}

func (l *libraryController) GetByID(ctx echo.Context) error {

	log.Println("Fetching book by id:", ctx.Param("id"))
	apiResponse := common.NewApiResponse()
	dto := new(dtos.BookDto)
	if err := ctx.Bind(dto); err != nil {
		apiResponse.Success = false
		apiResponse.Errors = []string{err.Error()}

		return ctx.JSON(http.StatusBadRequest, apiResponse)
	}

	BookDomain, err := l.libraryService.GetByID(ctx.Param("id"))
	if err != nil {
		apiResponse.Success = false
		apiResponse.Errors = []string{err.Error()}

		return ctx.JSON(http.StatusBadRequest, apiResponse) //here
	}

	apiResponse.Data = BookDomain
	apiResponse.Message = "Books gotten successfully"

	return ctx.JSON(http.StatusOK, apiResponse)

}

func (l *libraryController) Delete(ctx echo.Context) error {
	apiResponse := common.NewApiResponse()
	BookDto, err := l.libraryService.GetByID(ctx.Param("id"))
	if err != nil {
		apiResponse.Success = false
		apiResponse.Errors = []string{err.Error()}

		return ctx.JSON(http.StatusBadRequest, apiResponse) //here
	}
	apiResponse.Data = BookDto
	apiResponse.Message = "Books deleted successfully"

	return ctx.JSON(http.StatusOK, apiResponse)

}

func NewLibraryController(validator *validator.Validate, libraryService services.LibraryService) LibraryController {
	return &libraryController{
		validator:      validator,
		libraryService: libraryService,
	}
}
