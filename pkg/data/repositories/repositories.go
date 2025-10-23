package repositories

import (
	"gorm.io/gorm"
	"library/pkg/data/models"
)

type LibraryRepository interface {
	Create(*models.Book) error
	Save(*models.Book) error
	GetAll() ([]*models.Book, error)
	GetByID(string) (*models.Book, error)
	Delete(*models.Book) error
	Count() (int64, error)
}

type libraryRepository struct {
	db *gorm.DB
}

func (repository *libraryRepository) GetAll() ([]*models.Book, error) {
	var books []*models.Book
	err := repository.db.Find(&books).Error
	return books, err
}

func (repository *libraryRepository) Count() (int64, error) {
	var count int64
	err := repository.db.Model(&models.Book{}).Count(&count).Error
	return count, err
}

func (repository *libraryRepository) GetByID(s string) (*models.Book, error) {
	var book *models.Book
	var err = repository.db.First(&book, "id = ?", s).Error
	return book, err
}

func (repository *libraryRepository) Delete(s *models.Book) error {
	return repository.db.Delete(s).Error
}

func (repository *libraryRepository) Create(book *models.Book) error {
	return repository.db.Create(book).Error
}
func (repository *libraryRepository) Save(book *models.Book) error {
	return repository.db.Save(book).Error
}

func NewLibraryRepository(db *gorm.DB) LibraryRepository {
	return &libraryRepository{db: db}
}
