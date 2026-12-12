package library

import "testing"

func TestLibraryLifecycleAndErrors(t *testing.T) {
	lib := NewLibrary()

	book := Book{ID: "B1", Title: "The Go Programming Language", Author: "Donovan"}
	if err := lib.AddBook(book); err != nil {
		t.Fatalf("unexpected error adding book: %v", err)
	}

	// Duplicate ID must fail
	if err := lib.AddBook(book); err == nil {
		t.Fatal("expected error when adding duplicate book ID, got nil")
	}

	// Empty ID must fail
	if err := lib.AddBook(Book{ID: " ", Title: "Empty"}); err == nil {
		t.Fatal("expected error when adding book with empty ID, got nil")
	}

	// Borrowing nonexistent book must fail
	if err := lib.BorrowBook("B7"); err == nil {
		t.Fatal("expected error when borrowing missing book, got nil")
	}

	// Returning unborrowed book must fail
	if err := lib.ReturnBook("B1"); err == nil {
		t.Fatal("expected error when returning unborrowed book, got nil")
	}

	// Borrow B1 succeeds
	if err := lib.BorrowBook("B1"); err != nil {
		t.Fatalf("unexpected error borrowing B1: %v", err)
	}

	// Borrowing already borrowed book must fail
	if err := lib.BorrowBook("B1"); err == nil {
		t.Fatal("expected error when borrowing already borrowed book, got nil")
	}

	// Available list should be empty while B1 is borrowed
	if got := len(lib.ListAvailableBooks()); got != 0 {
		t.Fatalf("expected 0 available books, got %d", got)
	}

	// Return B1 succeeds
	if err := lib.ReturnBook("B1"); err != nil {
		t.Fatalf("unexpected error returning B1: %v", err)
	}

	// Available list should now contain B1
	available := lib.ListAvailableBooks()
	if len(available) != 1 || available[0].ID != "B1" {
		t.Fatalf("expected [B1] available, got %+v", available)
	}
}
