package main

import "errors"

func updateTaskStatus(id int, newDescription string) error {
	tasks, err := loadTask(filename)
	if err != nil {
		return err
	}

	found := false	

	for i, task := range tasks {
		if task.ID == id {
			tasks[i].Description = newDescription
			found = true
			break
		}
	}
	
	if !found {
		println("Task with ID", id, "not found.")
		return errors.New("task not found") // or return an error indicating that the task was not found
	}

	err = saveTasks(filename, tasks)
	if err != nil {
		return err
	}

	return nil
}