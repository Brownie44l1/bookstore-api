package store

import "github.com/Brownie44l1/bookstore-api/model"

type Store interface {
    CreateBook(book *model.Book) error
    GetBooks() ([]*model.Book, error)
    GetBookByID(id int) (*model.Book, error)
    UpdateBook(id int, updatedBook *model.Book) error
    DeleteBook(id int) error
}