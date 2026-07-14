package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type todo struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
	Title  string `json:"title"`
}

type database struct {
	NextID int    `json:"next_id"`
	Todos  []todo `json:"todos"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "version" {
		fmt.Fprintln(stdout, "todo-bench seed")
		return 0
	}

	if len(args) == 2 && args[0] == "add" {
		return addTodo(os.Getenv("TODO_DB"), args[1], stdout, stderr)
	}
	if len(args) == 1 && args[0] == "list" {
		return listTodos(os.Getenv("TODO_DB"), stdout, stderr)
	}

	fmt.Fprintln(stderr, "usage: todo <add|list|done>")
	return 2
}

func addTodo(path, title string, stdout, stderr io.Writer) int {
	title = strings.TrimSpace(title)
	if title == "" {
		fmt.Fprintln(stderr, "title must not be empty")
		return 1
	}

	state, err := loadDatabase(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	id := state.NextID
	state.NextID++
	state.Todos = append(state.Todos, todo{ID: id, Status: "active", Title: title})
	if err := saveDatabase(path, state); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	fmt.Fprintf(stdout, "added %d\n", id)
	return 0
}

func listTodos(path string, stdout, stderr io.Writer) int {
	state, err := loadDatabase(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	for _, item := range state.Todos {
		fmt.Fprintf(stdout, "%d\t%s\t%s\n", item.ID, item.Status, item.Title)
	}
	return 0
}

func loadDatabase(path string) (database, error) {
	if path == "" {
		return database{}, errors.New("TODO_DB must be set")
	}

	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return database{NextID: 1}, nil
	}
	if err != nil {
		return database{}, err
	}

	var state database
	if err := json.Unmarshal(contents, &state); err != nil {
		return database{}, err
	}
	if state.NextID < 1 {
		state.NextID = 1
	}
	return state, nil
}

func saveDatabase(path string, state database) error {
	contents, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return os.WriteFile(path, contents, 0o600)
}
