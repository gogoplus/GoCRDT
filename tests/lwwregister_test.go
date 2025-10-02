package tests

import (
    "testing"
    "time"
    "github.com/gogoplus/gocrdt/crdt"
)

func TestLWWRegisterBasic(t *testing.T) {
    r := crdt.NewLWWRegister()
    r.Set("node1", "v1", time.Now())
    r.Set("node2", "v2", time.Now().Add(1*time.Second))

    if r.Value() != "v2" {
        t.Errorf("expected v2, got %s", r.Value())
    }
}
