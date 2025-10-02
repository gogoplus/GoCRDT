package main

import (
    "fmt"
    "github.com/gogoplus/gocrdt/crdt"
)

// Example: Distributed Counter
func main() {
    counter := crdt.NewGCounter()
    counter.Increment("node1", 10)
    counter.Increment("node2", 7)

    fmt.Println("Distributed counter value:", counter.Value())
}
