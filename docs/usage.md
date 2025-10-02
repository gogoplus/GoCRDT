# GoCRDT Usage Guide

## Installation

```bash
go get github.com/gogoplus/gocrdt
```

## Creating a Counter

```go
import "github.com/gogoplus/gocrdt/crdt"

counter := crdt.NewGCounter()
counter.Increment("node1", 10)
counter.Increment("node2", 5)

fmt.Println(counter.Value()) // Output: 15
```

## Running with Docker Compose

```bash
docker-compose up
```

## Running with Kubernetes

```bash
helm install gocrdt ./helm/crdtkv
```

