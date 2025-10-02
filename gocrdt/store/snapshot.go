package store

import (
	"context"
	"time"

	"github.com/dgraph-io/badger/v4"
)

const snapshotPrefix = "snapshot:"

func (w *WALStore) SaveSnapshot(ctx context.Context, state []byte) (string, error) {
	key := snapshotPrefix + time.Now().UTC().Format(time.RFC3339Nano)
	err := w.db.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte(key), state)
	})
	if err != nil {
		return "", err
	}
	return key, nil
}

func (w *WALStore) LoadLatestSnapshot(ctx context.Context) ([]byte, string, error) {
	var payload []byte
	var keyOut string
	err := w.db.View(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		prefix := []byte(snapshotPrefix)
		var latestKey string
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			k := it.Item().Key()
			latestKey = string(k)
			v, err := it.Item().ValueCopy(nil)
			if err != nil {
				return err
			}
			payload = v
			keyOut = latestKey
		}
		return nil
	})
	return payload, keyOut, err
}

func (w *WALStore) CompactToSnapshot(ctx context.Context, state []byte, seqUpTo uint64) (string, error) {
	key, err := w.SaveSnapshot(ctx, state)
	if err != nil {
		return "", err
	}
	if err := w.Compact(ctx, seqUpTo); err != nil {
		return "", err
	}
	return key, nil
}
