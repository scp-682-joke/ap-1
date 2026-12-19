package library

type Library struct {
	Books map[string]Book
}

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

func (l Library) AddBook(book Book) {
	l.Books[book.ID] = book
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
