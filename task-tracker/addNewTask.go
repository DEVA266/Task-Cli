package main

import "time"



func addNewTask(description string) error {
	tasks, err := loadTask(filename)

	if err != nil {
		return err
	}

	newTask := Task{
		ID:          nextGreatId(tasks),
		Description: description,
		Status:      "todo",
		CreatedAt:   time.Now().Format(time.RFC3339),
		UpdatedAt:   time.Now().Format(time.RFC3339),
	}

	tasks = append(tasks, newTask)
	err = saveTasks(filename, tasks)

	if err != nil {
		return err
	}

	// Implementation for adding new task
	return nil
}

func nextGreatId(tasks []Task) int {
	maxID := 0
	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}
	return maxID + 1
}
