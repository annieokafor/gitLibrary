package services

import (
	"github.com/jinzhu/copier"
	"library/pkg/data/domains"
	"library/pkg/data/dtos"
	"library/pkg/data/models"
	"library/pkg/data/repositories"
	"log"
)

type LibraryService interface {
	GetByID(string) (*domains.BookDomain, error)
	List() ([]*domains.BookDomain, error)
	Update(string, *dtos.BookDto) (*domains.BookDomain, error)
	Create(*dtos.BookDto) (*domains.BookDomain, error)
	Delete(string) error
}
type libraryServices struct {
	libraryRepositories repositories.LibraryRepository
}

func (l *libraryServices) GetByID(id string) (*domains.BookDomain, error) {
	//i should log the book...either us
	book, err := l.libraryRepositories.GetByID(id)
	if err != nil {
		return nil, err
	} //a bokok

	log.Println("Fetching book by id:", book)
	domain := &domains.BookDomain{}
	err = copier.Copy(domain, book)
	if err != nil {
		return nil, err
	}
	return domain, nil
}

func (l *libraryServices) List() ([]*domains.BookDomain, error) {
	books, err := l.libraryRepositories.GetAll()
	if err != nil {
		return nil, err
	}
	bookDomains := make([]*domains.BookDomain, 0)

	for _, book := range books {
		domain := &domains.BookDomain{}
		err = copier.Copy(domain, book)
		if err != nil {
			return nil, err
		}
		bookDomains = append(bookDomains, domain)
	}
	return bookDomains, nil
}

func (l *libraryServices) Update(id string, dto *dtos.BookDto) (*domains.BookDomain, error) {

	book, err := l.libraryRepositories.GetByID(id)
	if err != nil {
		return nil, err
	}

	err = copier.Copy(dto, book)
	if err != nil {
		return nil, err
	}

	err = l.libraryRepositories.Save(book)
	if err != nil {
		return nil, err
	}
	domain := &domains.BookDomain{}
	//copy created book into domain
	err = copier.Copy(domain, book)
	if err != nil {
		return nil, err
	}
	return domain, nil

}

func (l *libraryServices) Create(dto *dtos.BookDto) (*domains.BookDomain, error) {

	book := models.NewBooks(dto)
	err := l.libraryRepositories.Create(book)
	if err != nil {
		return nil, err
	}
	domain := &domains.BookDomain{}
	//copy created book into domain
	err = copier.Copy(domain, book)
	if err != nil {
		return nil, err
	}
	return domain, nil

}

func (l *libraryServices) Delete(id string) error {
	book, err := l.libraryRepositories.GetByID(id)
	if err != nil {
		return err
	}
	err = l.libraryRepositories.Delete(book)
	if err != nil {
		return err
	}

	log.Println("Book deleted successfully")
	return nil
}

func NewLibraryServices(libraryRepositories repositories.LibraryRepository) LibraryService {
	return &libraryServices{
		libraryRepositories: libraryRepositories,
	}
}
