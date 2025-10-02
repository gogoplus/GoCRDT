package store

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/dgraph-io/badger/v4"
)

const (
	walMetaSeqKey = "wal:meta:seq"
	walPrefix     = "wal:" // wal:<020d seq> -> json(WALEntry)
)

// WALEntry is a single mutation record appended to WAL.
type WALEntry struct {
	Seq    uint64          `json:"seq"`
	Key    string          `json:"key"`
	Entry  json.RawMessage `json:"entry"`
	When   int64           `json:"when"`
	Source string          `json:"source"`
}

type WALStore struct {
	db  *badger.DB
	dir string

	seq uint64 // in-memory mirror
}

func NewWALStore(dir string) (*WALStore, error) {
	opts := badger.DefaultOptions(filepath.Clean(dir))
	opts = opts.WithLogger(nil)
	db, err := badger.Open(opts)
	if err != nil {
		return nil, err
	}
	w := &WALStore{db: db, dir: dir}
	if err := w.loadSeq(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return w, nil
}

func (w *WALStore) Close() error {
	return w.db.Close()
}

func (w *WALStore) loadSeq() error {
	return w.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(walMetaSeqKey))
		if err == badger.ErrKeyNotFound {
			atomic.StoreUint64(&w.seq, 0)
			return nil
		}
		if err != nil {
			return err
		}
		v, err := item.ValueCopy(nil)
		if err != nil {
			return err
		}
		var s uint64
		if err := json.Unmarshal(v, &s); err != nil {
			return err
		}
		atomic.StoreUint64(&w.seq, s)
		return nil
	})
}

// Append writes an entry to the WAL and returns the assigned sequence number.
func (w *WALStore) Append(ctx context.Context, key string, entry json.RawMessage, source string) (uint64, error) {
	var seq uint64
	err := w.db.Update(func(txn *badger.Txn) error {
		cur := atomic.AddUint64(&w.seq, 1)
		seq = cur
		we := WALEntry{
			Seq:    seq,
			Key:    key,
			Entry:  entry,
			When:   time.Now().UnixNano(),
			Source: source,
		}
		raw, err := json.Marshal(we)
		if err != nil {
			return err
		}
		k := []byte(fmt.Sprintf("%s%020d", walPrefix, seq))
		if err := txn.Set(k, raw); err != nil {
			return err
		}
		// persist new seq meta
		metaRaw, _ := json.Marshal(seq)
		if err := txn.Set([]byte(walMetaSeqKey), metaRaw); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return seq, nil
}

// ReadSince returns up to 'limit' entries with seq > since.
func (w *WALStore) ReadSince(ctx context.Context, since uint64, limit int) ([]WALEntry, error) {
	var out []WALEntry
	err := w.db.View(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		startKey := []byte(fmt.Sprintf("%s%020d", walPrefix, since+1))
		prefix := []byte(walPrefix)
		for it.Seek(startKey); it.ValidForPrefix(prefix) && (limit <= 0 || len(out) < limit); it.Next() {
			item := it.Item()
			val, err := item.ValueCopy(nil)
			if err != nil {
				return err
			}
			var e WALEntry
			if err := json.Unmarshal(val, &e); err != nil {
				return err
			}
			out = append(out, e)
		}
		return nil
	})
	return out, err
}

func (w *WALStore) LastSeq() uint64 {
	return atomic.LoadUint64(&w.seq)
}

// Compact deletes WAL entries up to and including seqUpTo.
// Caller should snapshot and ensure safety before compaction.
func (w *WALStore) Compact(ctx context.Context, seqUpTo uint64) error {
	prefix := []byte(walPrefix)
	return w.db.Update(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.IteratorOptions{Prefix: prefix, PrefetchValues: false})
		defer it.Close()
		toDelete := [][]byte{}
		for it.Seek(prefix); it.ValidForPrefix(prefix); it.Next() {
			k := it.Item().KeyCopy(nil)
			if len(k) < len(prefix)+20 {
				continue
			}
			seqPart := string(k[len(prefix):])
			var seq uint64
			if _, err := fmt.Sscanf(seqPart, "%020d", &seq); err != nil {
				continue
			}
			if seq <= seqUpTo {
				toDelete = append(toDelete, k)
			}
		}
		for _, k := range toDelete {
			if err := txn.Delete(k); err != nil {
				return err
			}
		}
		return nil
	})
}
