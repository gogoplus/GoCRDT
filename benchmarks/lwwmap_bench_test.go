package benchmarks

import (
    "testing"
    "time"
    "github.com/gogoplus/gocrdt/crdt"
)

// Benchmark for LWW-Map performance
func BenchmarkLWWMap(b *testing.B) {
    for i := 0; i < b.N; i++ {
        m := crdt.NewLWWMap()
        m.Set("node1", "key", "value", time.Now())
        _ = m.Value()
    }
}
