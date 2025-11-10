package store

import (
	"errors"

	"github.com/Brownie44l1/bookstore-api/model"
)

type MemoryStore struct {
	books  map[int]model.Book
	nextID int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		books:  make(map[int]model.Book),
		nextID: 1,
	}
}

func (s *MemoryStore) CreateBook(book *model.Book) error {
	book.ID = s.nextID
	s.books[s.nextID] = *book
	s.nextID++
	return nil
}

func (s *MemoryStore) GetBookByID(id int) (*model.Book, error) {
	book, exists := s.books[id]
	if !exists {
		return nil, errors.New("book not found")
	}
	copy := book
	return &copy, nil
}

func (s *MemoryStore) GetBooks() ([]model.Book, error) {
	result := make([]model.Book, 0, len(s.books))
	for _, b := range s.books {
		result = append(result, b)
	}
	return result, nil
}

func (s *MemoryStore) UpdateBook(id int, updatedBook *model.Book) error {
	_, exists := s.books[id]
	if !exists {
		return errors.New("book not found")
	}

	updatedBook.ID = id
	s.books[id] = *updatedBook
	return nil
}

func (s *MemoryStore) DeleteBook(id int) error {
	_, exists := s.books[id]
	if !exists {
		return errors.New("book not found")
	}

	delete(s.books, id)
	return nil
}
