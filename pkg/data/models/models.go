package models

import (
	"fmt"
	"library/pkg/data/dtos"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
	"gorm.io/gorm"
)

type Book struct {
	gorm.Model
	ID          string  `gorm:"primaryKey"`
	Title       string  `gorm:"title"`
	Author      string  `gorm:"author"`
	Genre       string  `gorm:"genre"`
	Description string  `gorm:"description"`
	Quantity    int64   `gorm:"quantity"`
	Cost        float64 `gorm:"cost"`
}

func NewBooks(dto *dtos.BookDto) *Book {
	book := new(Book)
	if err := copier.Copy(dto, book); err != nil {
		fmt.Println("failed to copy dto to entity:", err)
	}
	book.Title = dto.Title
	return book
}

func (b *Book) BeforeCreate(*gorm.DB) error {
	b.ID = uuid.NewString()

	return nil
}
