package library

import (
	"bufio"
	"fmt"
	"strings"
)

// Book represents a single book in the library collection.
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library manages a collection of books keyed by book ID.
type Library struct {
	books map[string]Book
}

// NewLibrary creates and initializes an empty Library.
func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

// AddBook adds a new book to the library or returns an error if its ID already exists.
func (l *Library) AddBook(b Book) error {
	if strings.TrimSpace(b.ID) == "" {
		return fmt.Errorf("book ID cannot be empty")
	}
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

// BorrowBook marks an available book as borrowed.
func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

// ReturnBook marks a borrowed book as returned.
func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

// ListAvailableBooks returns all books that are not currently borrowed.
func (l *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0)
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}

func promptLine(scanner *bufio.Scanner, label string) (string, bool) {
	fmt.Print(label)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

// RunMenu runs the interactive console menu for the library package.
func RunMenu(scanner *bufio.Scanner) {
	lib := NewLibrary()

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		choice, ok := promptLine(scanner, "> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			id, ok := promptLine(scanner, "ID: ")
			if !ok {
				return
			}
			title, ok := promptLine(scanner, "Title: ")
			if !ok {
				return
			}
			author, ok := promptLine(scanner, "Author: ")
			if !ok {
				return
			}
			err := lib.AddBook(Book{ID: id, Title: title, Author: author})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			id, ok := promptLine(scanner, "ID: ")
			if !ok {
				return
			}
			if err := lib.BorrowBook(id); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			id, ok := promptLine(scanner, "ID: ")
			if !ok {
				return
			}
			if err := lib.ReturnBook(id); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			available := lib.ListAvailableBooks()
			if len(available) == 0 {
				fmt.Println("No available books.")
				continue
			}
			for _, b := range available {
				fmt.Printf("- [%s] %s by %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid option. Please choose 0-4.")
		}
	}
}
