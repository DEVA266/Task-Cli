package main

import (
	"os"
	"strconv"
)


const filename = "data.json"

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func main() {

	if len(os.Args) < 2 {
		// println("Please provide an operation: add, update, delete, or updateStatus.")
		queryFormat()
		return
	}

	operation := os.Args[1]


	switch operation {
	case "add":
		if len(os.Args) < 3 {
			queryFormat()
			return
		}

		err := addNewTask(os.Args[2])
		if err != nil {
			println("Error adding task:", err)
			return
		}
		println("Task added successfully.")
		
	case "update":
		if len(os.Args) < 4 {
			queryFormat()
			return
		}
		// id := os.Args[2]
		newDescription := os.Args[3]
		idNum, err := strconv.Atoi(os.Args[2])
		if err != nil {
			println("Invalid task ID.")
			return
		}
		err = updateTask(idNum, newDescription)
		if err != nil {
			println("Error updating task:", err)
			return
		}
		// Implementation for updating a task
		println("Task updated successfully.")

	case "delete":
		if len(os.Args) < 3 {
			queryFormat()
			return
		}
		idNum, err := strconv.Atoi(os.Args[2])
		if err != nil {
			println("Invalid task ID.")
			return
		}
		err = deleteTask(idNum)
		if err != nil {
			println("Error deleting task:", err)
			return
		}
		println("Task deleted successfully.")
		
	case "mark-in-progress" :
		if len(os.Args) < 3 {
			queryFormat()
			return
		}
		idNum, err := strconv.Atoi(os.Args[2])
		if err != nil {
			println("Invalid task ID.")
			return
		}
		// newStatus := os.Args[3]
		err = updateTaskStatus(idNum, "mark-in-progress")
		if err != nil {
			println("Error updating task status:", err)
			return
		}
		println("Task status updated successfully.")	
	
	case "mark-done" :
		if len(os.Args) < 3 {
			queryFormat()
			return
		}
		idNum, err := strconv.Atoi(os.Args[2])
		if err != nil {
			println("Invalid task ID.")
			return
		}
		err = updateTaskStatus(idNum, "mark-done")
		if err != nil {
			println("Error updating task status:", err)
			return
		}
		println("Task status updated successfully.")

	case "list":
		if len(os.Args) < 3 {
			err := listTask("")
			if err != nil {
				println("Error listing tasks:", err)
				return
			}
		} else {
			err := listTask(os.Args[2])
			if err != nil {
				println("Error listing tasks:", err)
				return
			}
		}

	default:
		println("Invalid operation. Use create, read, update, or delete.")
	}
}