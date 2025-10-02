package tests

import (
    "testing"
    "time"
    "github.com/gogoplus/gocrdt/crdt"
)

func TestLWWMapBasic(t *testing.T) {
    m := crdt.NewLWWMap()
    m.Set("node1", "k1", "v1", time.Now())
    m.Set("node2", "k1", "v2", time.Now().Add(1*time.Second))

    val, ok := m.Get("k1")
    if !ok || val != "v2" {
        t.Errorf("expected v2, got %s", val)
    }
}
