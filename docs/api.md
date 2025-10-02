# GoCRDT API Reference

This document summarizes the public API surface.

## CRDTs

### GCounter

```go
c := crdt.NewGCounter()
c.Increment("node1", 5)
value := c.Value()
```

### PNCounter

```go
c := crdt.NewPNCounter()
c.Increment("node1", 3)
c.Decrement("node1", 1)
```

### OR-Set

```go
s := crdt.NewORSet()
s.Add("node1", "apple")
s.Remove("node2", "apple")
```

### LWW-Register

```go
r := crdt.NewLWWRegister()
r.Set("node1", "v1", time.Now())
```

### LWW-Map

```go
m := crdt.NewLWWMap()
m.Set("node1", "key", "value", time.Now())
```

