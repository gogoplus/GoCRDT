package benchmarks

import (
    "testing"
    "github.com/gogoplus/gocrdt/crdt"
)

// Benchmark for OR-Set performance
func BenchmarkORSet(b *testing.B) {
    for i := 0; i < b.N; i++ {
        s := crdt.NewORSet()
        s.Add("node1", "item1")
        s.Remove("node2", "item1")
        _ = s.Value()
    }
}
