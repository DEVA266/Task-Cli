package main

import "errors"

func deleteTask(id int) error {
	tasks, err := loadTask(filename)
	if err != nil {
		return err
	}

	found := false
	newTask := []Task{}

	for _, task := range tasks {
		if task.ID != id {
			newTask = append(newTask, task)
		} else {
			found = true
		}
	}
	if !found {
		println("Task with ID", id, "not found.")
		return errors.New("task not found") // or return an error indicating that the task was not found
	}

	err = saveTasks(filename, newTask)
	if err != nil {
		return err
	}
	return nil	
}