package main

import "fmt"

func queryFormat() {
	fmt.Println(`
Usage:

task-cli add "task description"

task-cli update <id> "new description"

task-cli delete <id>

task-cli mark-in-progress <id>

task-cli mark-done <id>

task-cli list

task-cli list done

task-cli list todo

task-cli list in-progress
`)
}