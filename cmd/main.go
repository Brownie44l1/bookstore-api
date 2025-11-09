package main

import (
	"strconv"
	"sync"
)

type Storage interface {
    CreateBook(book *Book) error
    GetBooks() ([]*Book, error)
    GetBookByID(id string) (*Book, error)
    UpdateBook(id string, updatedBook *Book) error
    DeleteBook(id string) error
}

type Book struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	Author        string `json:"author"`
	PublishedYear string `json:"published_year,omitempty"`
	Genre         string `json:"genre,omitempty"`
	ISBN          string `json:"isbn,omitempty"`
}

type MemoryStore struct {
	mu sync.RWMutex
	books map[string]*Book
	nextID int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		books: make(map[string]*Book),
		nextID: 1,
	}
}

func (s *MemoryStore) CreateBook(book *Book) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	book.ID = s.nextID
	s.books[strconv.Itoa(book.ID)] = book

	s.nextID++
	return nil
}

func (s *MemoryStore) GetBooks() ([]*Book, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	
}