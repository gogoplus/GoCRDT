package main

import (
    "fmt"
    "time"
    "github.com/gogoplus/gocrdt/crdt"
)

// Example: Chat application using LWW-Register
func main() {
    chat := crdt.NewLWWRegister()

    chat.Set("node1", "Hello from node1!", time.Now())
    chat.Set("node2", "Hello from node2!", time.Now().Add(1*time.Second))

    fmt.Println("Latest chat message:", chat.Value())
}
