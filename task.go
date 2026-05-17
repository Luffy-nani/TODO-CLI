package main

import "fmt"

type Task struct {
	ID        int
	Title     string
	Tag       string
	Completed bool
}

type Displayable interface {
	Display()
}

func (t Task) Display() {
	status := "[ ]"
	if t.Completed {
		status = "[✓]"
	}
	fmt.Printf("%s #%d | %-20s | tag: %s\n", status, t.ID, t.Title, t.Tag)
}
