package main

import (
	"errors"
	"fmt"
)

var tasks []Task
var tagIndex map[string][]int
var nextId int = 1

func AddTask(title string, tag string) {
	task := Task{
		ID:        nextId,
		Title:     title,
		Tag:       tag,
		Completed: false,
	}

	tasks = append(tasks, task) // append isnt method..is a function
	if tagIndex == nil {
		tagIndex = make(map[string][]int)
	}

	tagIndex[tag] = append(tagIndex[tag], nextId)
	nextId++

}

func ListTasks() {
	if len(tasks) == 0 {
		fmt.Println("No Tasks!")
		return
	}

	for _, task := range tasks {
		task.Display()
	}
}

func CompletedTask(id int) error {
	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Completed = true
			return nil
		}
	}
	return errors.New("Tasks not found")
}

func DeleteTask(id int) error {
	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return nil // return nil when you have errros usage..else just return is enough
		}
	}
	return errors.New("Task not found")
}

func ListByTag(tag string) {
	ids, exists := tagIndex[tag]
	if !exists {
		fmt.Println("No tasks with that tag!")
		return
	}
	for _, id := range ids {
		for _, task := range tasks {
			if task.ID == id && !task.Completed {
				task.Display()
			}
		}
	}
}
