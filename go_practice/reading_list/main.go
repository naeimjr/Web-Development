package main

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrEmptyTitle  = errors.New("book title cannot be empty")
	ErrBookNotFound = errors.New("book not found")
)

type Book struct {
	ID    int
	Title string
	Read  bool
}

type ReadingList struct {
	books []Book
}

func (list *ReadingList) Add(title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrEmptyTitle
	}

	book := Book{
		ID:    len(list.books) + 1,
		Title: title,
	}
	list.books = append(list.books, book)
	return nil
}

func (list *ReadingList) MarkAsRead(id int) error {
	for i := range list.books {
		if list.books[i].ID == id {
			list.books[i].Read = true
			return nil
		}
	}

	return fmt.Errorf("%w: ID %d", ErrBookNotFound, id)
}

func (list ReadingList) UnreadCount() int {
	count := 0
	for _, book := range list.books {
		if !book.Read {
			count++
		}
	}
	return count
}

func (list ReadingList) Print() {
	fmt.Println("My reading list:")

	for _, book := range list.books {
		status := "unread"
		if book.Read {
			status = "read"
		}

		fmt.Printf("%d. %s — %s\n", book.ID, book.Title, status)
	}
}

func main() {
	var list ReadingList

	for _, title := range []string{
		"The Go Programming Language",
		"The Pragmatic Programmer",
		"Learning Go",
	} {
		if err := list.Add(title); err != nil {
			fmt.Println("Could not add book:", err)
			return
		}
	}

	if err := list.MarkAsRead(2); err != nil {
		fmt.Println("Could not update book:", err)
		return
	}

	list.Print()
	fmt.Printf("Unread books: %d\n", list.UnreadCount())
}