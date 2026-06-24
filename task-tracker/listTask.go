package main

func listTask(filter string) error {
	tasks, err := loadTask(filename)
	if err != nil {
		return err
	}

	if filter == "" {
		for _, task := range tasks {
			println("ID:", task.ID, "Description:", task.Description, "Status:", task.Status, "Created At:", task.CreatedAt, "Updated At:", task.UpdatedAt)
		}
	} else {
		found := false
		for _, task := range tasks {
			if task.Description == filter {
				println("ID:", task.ID, "Description:", task.Description, "Status:", task.Status, "Created At:", task.CreatedAt, "Updated At:", task.UpdatedAt)
				found = true
			}
		}
		if !found {
			println("No tasks found with the description:", filter)
		}
	}

	return nil
}	