package tests

import (
    "testing"
    "github.com/gogoplus/gocrdt/crdt"
)

func TestORSetBasic(t *testing.T) {
    s := crdt.NewORSet()
    s.Add("node1", "apple")
    s.Remove("node1", "apple")
    values := s.Value()
    if len(values) != 0 {
        t.Errorf("expected empty set, got %v", values)
    }
}
