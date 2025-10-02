package tests

import (
    "testing"
    "github.com/gogoplus/gocrdt/crdt"
)

func TestGCounterBasic(t *testing.T) {
    c := crdt.NewGCounter()
    c.Increment("node1", 5)
    c.Increment("node2", 3)
    if c.Value() != 8 {
        t.Errorf("expected 8, got %d", c.Value())
    }
}
