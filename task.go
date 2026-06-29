package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Task struct {
	ID     int    `json:"id"`
	Task   string `json:"task"`
	Status bool   `json:"status"`
}

// shoul  be global
var nextID = 1   //keeps growing
var tasks []Task //holds al the data as it grows

func main() {

	load()
	if len(os.Args) < 2 {
		fmt.Println("enter the commands todo command  task")
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Please provide a task")
			return
		}
		text := os.Args[2]
		add(text)
		
	case "list":
		listTask()

	case "done":

		if len(os.Args) < 3 {
			fmt.Println("Please provide an id")
			return
		}
		var id int
		fmt.Sscanf(os.Args[2], "%d", &id)
		doneTask(id)
		fmt.Printf("item %d is  done", id)

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Enter the id of item to be deleted")
			return
		}
		var id int
		fmt.Sscanf(os.Args[2], "%d", &id) //to convert input from string to int
		deleteTask(id)
		fmt.Printf("item %d deleted", id)

	default:
		fmt.Println("Unknown command")

	}

}

// add function
func add(text string) {

	task := Task{
		ID:     nextID,
		Task:   text,
		Status: false,
	}
	nextID++

	tasks = append(tasks, task)
	saveTasks()
	fmt.Printf("This is the task added: %s %d", text, task.ID)
}

func listTask() {
	if len(tasks) == 0 {
		fmt.Printf("There are no task found")
		return
	}

	fmt.Printf("Tasks are following\n")
	for _, task := range tasks {
		status := ""
		if task.Status {
			status = "✅"
		}

		fmt.Printf("%d [%s] %s \n", task.ID, status, task.Task)
	}
}

func saveTasks() {
	data, err := json.MarshalIndent(tasks, "", " ")

	if err != nil {
		fmt.Printf("Failed to unmarshl: %s", err)
		return
	}

	err = os.WriteFile("task.json", data, 0644)

	if err != nil {
		fmt.Printf("Failed to write to the task.json: %s", err)
		return
	}

}

func load() {
	data, err := os.ReadFile("task.json")
	if err != nil {
		fmt.Println("Failed to read the file task.json")
		return
	}

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		fmt.Println("Failed to unmarshal: ", err)
		return
	}



	for _, task := range tasks {
		if task.ID >= nextID {
			nextID = task.ID + 1
		}
	}
}

func doneTask(id int) {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Status = true
			saveTasks()
			fmt.Printf("Task %d marked as done \n", id)
			return
		}

	}

	fmt.Printf("Task %d not found", id)
}

func deleteTask(id int) {
	for i := range tasks {
		if tasks[i].ID == id {
			//remove the task
			// nb delete keyword to remove is used in maps not in slices. to delete in slices we use slice = append(slice[:index],slice[index+1:]...)
			tasks = append(tasks[:i], tasks[i+1:]...)
			saveTasks()
			return
		}
	}

	fmt.Printf("Task %d not found", id)
}
