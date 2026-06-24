# Task Tracker CLI

A simple Command Line Interface (CLI) application built with Go for tracking and managing tasks.

This project allows users to create, update, delete, and manage tasks directly from the terminal. Tasks are stored locally in a JSON file, making the application lightweight and easy to use.

> Project Challenge: https://roadmap.sh/projects/task-tracker

## Features

* Add new tasks
* Update existing tasks
* Delete tasks
* Mark tasks as in progress
* Mark tasks as done
* List all tasks
* List tasks by status:

  * todo
  * in-progress
  * done
* Persistent storage using JSON

---

## Project Structure

```text
task-tracker/
│
├── addNewTask.go
├── deleteTask.go
├── listTask.go
├── loadTask.go
├── main.go
├── query_format.go
├── saveTask.go
├── updateTask.go
├── updateTaskStatus.go
├── data.json
└── go.mod
```

---

## Requirements

* Go 1.20 or later

Verify installation:

```bash
go version
```

---

## Clone the Repository

```bash
git clone https://github.com/DEVA266/Task-Cli.git
cd Task-Cli/task-tracker
```

---

## Run the Application

Since the project contains multiple Go files in the same package, run the project using:

```bash
go run .
```

### Add a Task

```bash
go run . add "Learn Go"
```

Output:

```text
Task added successfully (ID: 1)
```

---

### Update a Task

```bash
go run . update 1 "Learn Go deeply"
```

---

### Delete a Task

```bash
go run . delete 1
```

---

### Mark Task as In Progress

```bash
go run . mark-in-progress 1
```

---

### Mark Task as Done

```bash
go run . mark-done 1
```

---

### List All Tasks

```bash
go run . list
```

---

### List Completed Tasks

```bash
go run . list done
```

---

### List Todo Tasks

```bash
go run . list todo
```

---

### List In-Progress Tasks

```bash
go run . list in-progress
```

---

## Build Executable

Build the project:

```bash
go build -o task-cli
```

Run commands using the generated executable:

```bash
./task-cli add "Learn Go"
./task-cli list
./task-cli mark-done 1
```

---

## Task Format

Tasks are stored in `data.json` using the following structure:

```json
{
  "id": 1,
  "description": "Learn Go",
  "status": "todo",
  "createdAt": "2026-06-24T10:00:00Z",
  "updatedAt": "2026-06-24T10:00:00Z"
}
```

### Fields

| Field       | Description                 |
| ----------- | --------------------------- |
| id          | Unique task identifier      |
| description | Task description            |
| status      | todo, in-progress, or done  |
| createdAt   | Task creation timestamp     |
| updatedAt   | Last modification timestamp |

---

## Learning Outcomes

This project demonstrates:

* Go Structs
* JSON Encoding / Decoding
* File Handling
* Command Line Arguments
* CRUD Operations
* Error Handling
* Package Organization
* Go Project Structure

---

## Author

**Deva TS**

GitHub: https://github.com/DEVA266

---

## License

This project is open source and available under the MIT License.
