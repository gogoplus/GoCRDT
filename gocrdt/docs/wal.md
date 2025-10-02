# WAL (Write-Ahead Log)

This WAL implementation persists append-only WALEntry records in BadgerDB under keys `wal:<020d seq>`.
Use `Append` to persist new mutations, and `ReadSince` to fetch deltas for anti-entropy replication.
Snapshots can be stored with `SaveSnapshot` and used to compact the WAL with `Compact`/`CompactToSnapshot`.
