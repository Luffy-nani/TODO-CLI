package main

import (
	"bufio" //stands for buffered input and output
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("====WELCOME TO TODO CLI=====")

	for { //infinite loop syntax
		fmt.Println("\n1. Add task")
		fmt.Println("2. List all tasks")
		fmt.Println("3. Complete a task")
		fmt.Println("4. Delete a task")
		fmt.Println("5. List by tag")
		fmt.Println("6. Exit")
		fmt.Print("\nChoose: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			fmt.Println("Enter the title")
			title, _ := reader.ReadString('\n') // \n shouldntv be in double quotes
			title = strings.TrimSpace(title)

			fmt.Print("Tag: ")
			tag, _ := reader.ReadString('\n')
			tag = strings.TrimSpace(tag)

			AddTask(title, tag)
			fmt.Println("Task added")
		case "2":
			ListTasks()
		case "3":
			fmt.Print("Task ID to complete: ")
			idInput, _ := reader.ReadString('\n')
			idInput = strings.TrimSpace(idInput)

			// id is a int but we got input as string so convert to int
			id, err := strconv.Atoi(idInput)
			if err != nil {
				fmt.Println("Invalid ID!")
				continue
			}
			err = CompletedTask(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Task completed!")
			}
		case "4":
			fmt.Print("Task ID to delete: ")
			idInput, _ := reader.ReadString('\n')
			idInput = strings.TrimSpace(idInput)
			id, err := strconv.Atoi(idInput)
			if err != nil {
				fmt.Println("Invalid ID!")
				continue
			}
			err = DeleteTask(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Task deleted!")
			}
		case "5":
			fmt.Print("Tag to filter: ")
			tag, _ := reader.ReadString('\n')
			tag = strings.TrimSpace(tag)
			ListByTag(tag)
		case "6":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Invalid choice,try again!")
		}

	}

}
