# GoCRDT Design Notes

## Architecture

GoCRDT is built around the concept of **Conflict-Free Replicated Data Types (CRDTs)**.
It ensures eventual consistency without requiring coordination between nodes.

### Key Concepts

- **CRDTs**: Special data structures that can be merged without conflicts.
- **Anti-Entropy Protocol**: Nodes gossip their state periodically to ensure convergence.
- **Persistence**: Write-Ahead Logs + Snapshots ensure durability.
- **Transport**: Supports HTTP and gRPC replication.
- **Security**: Optional mTLS for secure communication.

### Supported CRDTs

1. **GCounter** - Grow-only counter
2. **PNCounter** - Positive-Negative counter
3. **OR-Set** - Observed-Remove Set
4. **LWW-Register** - Last-Write-Wins register
5. **LWW-Map** - Last-Write-Wins map

