package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Todo struct {
	ID   int
	Task string
}

const file = "todos.json"

// 主函数
func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Println("go run main.go add 写作业   ->  添加任务")
		fmt.Println("go run main.go list     ->  查看所有任务")
		return
	}
	switch args[1] {
	case "add":
		add(args[2])
	case "list":
		list()
	}
}

func add(task string) {
	todos := readFile()

	newtodo := Todo{
		ID:   len(todos) + 1,
		Task: task,
	}
	todos = append(todos, newtodo)

	saveFile(todos)

	fmt.Println("添加成功:", task)
}

func list() {
	todos := readFile()
	fmt.Println("\n   任务列表:")
	for _, todo := range todos {
		fmt.Printf("%d.%s\n", todo.ID, todo.Task)
	}
}

func readFile() []Todo {
	var todos []Todo

	if _, err := os.Stat(file); os.IsNotExist(err) {
		return todos
	}

	data, _ := os.ReadFile(file)
	json.Unmarshal(data, &todos)
	return todos
}

func saveFile(todos []Todo) {
	data, _ := json.MarshalIndent(todos, "", "  ")
	os.WriteFile(file, data, 0644)
}
