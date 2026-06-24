package main

import (
	"encoding/json"
	"os"
)

// const filename = "data.json"

func loadTask(filename string) ([]Task, error) {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		err := os.WriteFile(filename, []byte("[]"), 0644)
		if err != nil {
			return nil, err
		}
	}
	
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil	
}