package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)
type Task struct {
    Description string
    Completed   bool
}


var tasks []Task // A slice to store tasks temporarily

func main() {

	tasks = loadTasks() // Always load tasks first

	if len(os.Args) < 2 {
		fmt.Println("Please provide a command!")
		return
	}
	command := os.Args[1]

	// Decide what to do based on the command
	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Please provide a task to add!")
			return
		}
		task := Task{Description: os.Args[2], Completed: false}
        tasks = append(tasks, task)
 
		saveTasks(tasks)
		fmt.Println("Task added:", task.Description)

	case "list":
		if len(tasks) == 0 {
			fmt.Println("No tasks yet! Add one using: go run main.go add \"Your task here\"")
			return
		}
		fmt.Println("Your tasks:")
		for i, t := range tasks {
         status := "[ ]"
        if t.Completed {
         status = "[x]"
    }
    fmt.Printf("%d. %s %s\n", i+1, status, t.Description)


		}

	case "done":
        if len(os.Args) < 3 {
            fmt.Println("Please provide the task number to mark as done!")
            return
        }

        num, err := strconv.Atoi(os.Args[2])
        if err != nil {
            fmt.Println("Invalid task number:", os.Args[2])
            return
        }

        if num < 1 || num > len(tasks) {
            fmt.Println("Task number out of range!")
            return
        }

        index := num - 1
        tasks[index].Completed = true
        saveTasks(tasks)
        fmt.Println("Marked task as done:", tasks[index].Description)

    default:
        fmt.Println("Unknown command:", command)
    }
}


func saveTasks(tasks []Task) {
    file, err := os.Create("tasks.txt")
    if err != nil {
        fmt.Println("Error saving tasks:", err)
        return
    }
    defer file.Close()

    for _, t := range tasks {
        line := fmt.Sprintf("%s|%v\n", t.Description, t.Completed)
        file.WriteString(line)
    }
}


func loadTasks() []Task {
    var loadedTasks []Task

    data, err := os.ReadFile("tasks.txt")
    if err != nil {
        return loadedTasks // Return empty if file doesn't exist
    }

    lines := strings.Split(string(data), "\n")
    for _, line := range lines {
        if strings.TrimSpace(line) == "" {
            continue
        }

        parts := strings.Split(line, "|")
        if len(parts) != 2 {
            continue
        }

        description := parts[0]
        completed := parts[1] == "true"

        loadedTasks = append(loadedTasks, Task{
            Description: description,
            Completed:   completed,
        })
    }

    return loadedTasks
}

