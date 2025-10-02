# Replication (Anti-Entropy)

This release includes a simple HTTP push/pull anti-entropy client (`replication.Client`) and server handler (`api.ReplicationHandler`).
The client sends a batch of WALEntry objects to peer `/replicate/push?s=<since>&limit=<n>` and applies incoming peer deltas.
