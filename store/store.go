package store

import "github.com/Brownie44l1/bookstore-api/store"

type Storage interface {
    CreateBook(book *Book) error
    GetBooks() ([]*Book, error)
    GetBookByID(id string) (*Book, error)
    UpdateBook(id string, updatedBook *Book) error
    DeleteBook(id string) error
}