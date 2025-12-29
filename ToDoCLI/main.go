package main

import (
	"fmt"
	"os"
	"todocli/operations"
)

/*
Task Types : Add, List, Update, Delete
Mark tasks : ToDo, In-Progress, Done
*/

func main() {

	// Initialize operations
	jsonOp := operations.Init("./operations/tasks.json")
	var ops operations.Operations = jsonOp

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Need to have task description in the command")
			os.Exit(1)
		}
		description := os.Args[2]
		err := ops.AddTask(description)
		if err != nil {
			fmt.Println("Error while adding task, ", err)
			os.Exit(1)
		}
		fmt.Println("Task Added sucessfully")
	case "update":
		if len(os.Args) < 5 {
			fmt.Println("Need to have id and atleast description/status to update")
			os.Exit(1)
		}
		id := os.Args[2]
		description := os.Args[3]
		status := os.Args[4]
		err := ops.UpdateTask(id, description, status)
		if err != nil {
			fmt.Println("Error while updating task, ", err)
			os.Exit(1)
		}
		fmt.Println("Task Updated sucessfully")
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Please provide id in the command")
			os.Exit(1)
		}
		id := os.Args[2]
		err := ops.DeleteTask(id)
		if err != nil {
			fmt.Println("Error while deleting tasks", err)
			os.Exit(1)
		}
		fmt.Println("Task Deleted sucessfully")
	case "list":
		if len(os.Args) < 3 {
			tasks, err := ops.ListTasks()
			if err != nil {
				fmt.Println("Error while getting all tasks", err)
				os.Exit(1)
			}
			fmt.Println("List of tasks : ", tasks)
			os.Exit(0)
		}
		id := os.Args[2]
		task, err := ops.GetTask(id)
		if err != nil {
			fmt.Printf("Error while trying to get task with id %s : %s", id, err)
			os.Exit(1)
		}
		fmt.Printf("Task with id %s : %s", id, task)
	default:
		fmt.Println("Unknown command: ", command)
	}
}
