package main

import (
    "fmt"
    "github.com/gogoplus/gocrdt/crdt"
)

// Example: Collaborative To-Do list using OR-Set
func main() {
    todos := crdt.NewORSet()

    todos.Add("node1", "Buy milk")
    todos.Add("node2", "Write blog post")
    todos.Remove("node1", "Buy milk")

    fmt.Println("Current To-Do list:", todos.Value())
}
