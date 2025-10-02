package tests

import (
    "testing"
    "github.com/gogoplus/gocrdt/crdt"
)

func TestPNCounterBasic(t *testing.T) {
    c := crdt.NewPNCounter()
    c.Increment("node1", 5)
    c.Decrement("node1", 2)
    if c.Value() != 3 {
        t.Errorf("expected 3, got %d", c.Value())
    }
}
