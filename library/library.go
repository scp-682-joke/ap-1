package library

import (
	"errors"
	"fmt"
)

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

func (l *Library) AddBook(id, title, author string) error {
	if id == "" || title == "" {
		return errors.New("book ID and title are required")
	}
	if _, exists := l.Books[id]; exists {
		return fmt.Errorf("book with ID %q already exists", id)
	}

	l.Books[id] = Book{
		ID:         id,
		Title:      title,
		Author:     author,
		IsBorrowed: false,
	}
	return nil
}

func (l Library) BorrowBook(id string) bool {
	book, exists := l.Books[id]
	if !exists || book.IsBorrowed {
		return false
	}
	book.IsBorrowed = true
	l.Books[id] = book
	return true
}

func (l Library) ReturnBook(id string) bool {
	book, exists := l.Books[id]
	if !exists || !book.IsBorrowed {
		return false
	}
	book.IsBorrowed = false
	l.Books[id] = book
	return true
}

func (l Library) ListAvailableBooks() []Book {
	availableBooks := []Book{}
	for _, book := range l.Books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}
	}
	return availableBooks
}
