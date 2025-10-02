# GoCRDT

[![Go Reference](https://pkg.go.dev/badge/github.com/gogoplus/gocrdt.svg)](https://pkg.go.dev/github.com/gogoplus/gocrdt)
[![Go Report Card](https://goreportcard.com/badge/github.com/gogoplus/gocrdt)](https://goreportcard.com/report/github.com/gogoplus/gocrdt)
[![CI](https://github.com/gogoplus/gocrdt/actions/workflows/ci.yml/badge.svg)](https://github.com/gogoplus/gocrdt/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/gogoplus/gocrdt/branch/main/graph/badge.svg)](https://codecov.io/gh/gogoplus/gocrdt)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**GoCRDT** is a production-ready **Conflict-Free Replicated Data Types (CRDT)** library for Go.  
It helps you build **eventually consistent**, distributed applications with ease.

---

## ✨ Features

- 🔢 **CRDTs**: GCounter, PNCounter, OR-Set, LWW-Register, LWW-Map  
- 💾 **Persistence**: Write-Ahead Log (Badger/Bolt), Snapshots  
- 🌐 **Networking**: HTTP & gRPC sync with anti-entropy  
- 🔒 **Security**: mTLS support for secure replication  
- 🚀 **Deployment**: Docker Compose & Helm charts for Kubernetes  
- 🧪 **Tests & Benchmarks**: Built-in CI/CD + Go benchmarks  

---

## 📦 Installation

```bash
go get github.com/gogoplus/gocrdt
```

---

## 🚀 Quick Start

```go
package main

import (
    "fmt"
    "github.com/gogoplus/gocrdt/crdt"
)

func main() {
    counter := crdt.NewGCounter()
    counter.Increment("node1", 5)
    counter.Increment("node2", 3)

    fmt.Println("Total:", counter.Value()) // Output: 8
}
```

---

## 🔗 Running Multi-Node Example

With Docker Compose:

```bash
docker-compose up
```

With Helm on Kubernetes:

```bash
helm install gocrdt ./helm/crdtkv
```

---

## 📚 Documentation

- [Docs Overview](./docs/README.md)  
- [API Reference](https://pkg.go.dev/github.com/gogoplus/gocrdt)  
- [Design Notes](./docs/design.md)  

---

## 🤝 Contributing

Contributions welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md).  
Before submitting a PR, run:

```bash
go vet ./...
go test -race ./...
golangci-lint run ./...
```

---

## 📜 License

MIT © [GoGoPlus](https://github.com/gogoplus)
