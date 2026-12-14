package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Item interface {
	ID() string
	Title() string
	LoanDays() int
}

type Book struct {
	id, title, author string
	pages             int
}

func (b Book) ID() string {
	return b.id
}
func (b Book) Title() string {
	return b.title
}
func (b Book) LoanDays() int {
	return 21
}
func (b Book) String() string {
	return fmt.Sprintf("Book %s \"%s\"", b.id, b.title)
}

type Magazine struct {
	id, title, author string
	issue             int
}

func (m Magazine) ID() string {
	return m.id
}
func (m Magazine) Title() string {
	return m.title
}
func (m Magazine) LoanDays() int {
	return 7
}
func (m Magazine) String() string {
	return fmt.Sprintf("Magazine %s \"%s\"", m.id, m.title)
}

type DVD struct {
	id, title string
	minutes   int
}

func (d DVD) ID() string {
	return d.id
}
func (d DVD) Title() string {
	return d.title
}
func (d DVD) LoanDays() int {
	return 3
}
func (d DVD) String() string {
	return fmt.Sprintf("DVD %s \"%s\"", d.id, d.title)
}

type ByTitle []Item

func (b ByTitle) Len() int {
	return len(b)
}
func (b ByTitle) Swap(i, j int) {
	b[i], b[j] = b[j], b[i]
}
func (b ByTitle) Less(i, j int) bool {
	return strings.ToLower(b[i].Title()) < strings.ToLower(b[j].Title())
}

func DueDate(it Item, borrowed time.Time) time.Time {
	return borrowed.Add(time.Duration(it.LoanDays()) * 24 * time.Hour)
}

func Describe(it Item) string {
	switch x := it.(type) {
	case Book:
		return fmt.Sprintf("by %s, %d pages", x.author, x.pages)
	case Magazine:
		return fmt.Sprintf("issue %d", x.issue)
	case DVD:
		return fmt.Sprintf("%d min", x.minutes)
	}
	return ""
}

func main() {
	catalog := []Item{
		Book{id: "B-1", title: "The Gopher's Handbook", author: "A. Gopher", pages: 352},
		Book{id: "B-2", title: "web Apps with Gin", author: "D. Coder", pages: 280},
		Magazine{id: "M-3", title: "Algorithms Today", issue: 7},
		Magazine{id: "M-7", title: "Go Monthly", issue: 42},
		DVD{id: "D-1", title: "Gophers in Space", minutes: 95},
	}

	sort.Sort(ByTitle(catalog))

	borrowed := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)

	for _, item := range catalog {
		due := DueDate(item, borrowed)
		fmt.Printf("%-4s %-22s %-25s due %s\n", item.ID(), item.Title(), Describe(item), due.Format("02 Jan 2006"))
	}

	fmt.Println(catalog[0])
	fmt.Println(catalog[2])
}
