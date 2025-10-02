package benchmarks

import (
    "testing"
    "github.com/gogoplus/gocrdt/crdt"
)

// Benchmark for GCounter performance
func BenchmarkGCounter(b *testing.B) {
    for i := 0; i < b.N; i++ {
        c := crdt.NewGCounter()
        c.Increment("node1", 1)
        c.Increment("node2", 1)
        _ = c.Value()
    }
}
