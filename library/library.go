package library

import (
	"bufio"
	"fmt"
	"sort"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}

func (l *Library) ReturnBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	b.IsBorrowed = false
	l.books[id] = b
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	available := []Book{}
	for _, b := range l.books {
		if !b.IsBorrowed {
			available = append(available, b)
		}
	}
	sort.Slice(available, func(i, j int) bool {
		return available[i].ID < available[j].ID
	})
	return available
}

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "0"
	}
	return strings.TrimSpace(line)
}

func Run(reader *bufio.Reader) {
	lib := NewLibrary()
	fmt.Println("=== Library ===")
	for {
		fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		choice := readLine(reader, "> ")
		switch choice {
		case "1":
			id := readLine(reader, "ID: ")
			title := readLine(reader, "Title: ")
			author := readLine(reader, "Author: ")
			if err := lib.AddBook(Book{ID: id, Title: title, Author: author}); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			id := readLine(reader, "ID: ")
			if err := lib.BorrowBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			id := readLine(reader, "ID: ")
			if err := lib.ReturnBook(id); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
