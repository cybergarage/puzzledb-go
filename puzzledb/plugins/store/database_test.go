// Copyright (C) 2022 The PuzzleDB Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package store_test

import (
	"errors"
	"testing"

	"github.com/cybergarage/puzzledb-go/puzzledb/context"
	"github.com/cybergarage/puzzledb-go/puzzledb/document"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/document/cbor"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/key/tuple"
	plugin "github.com/cybergarage/puzzledb-go/puzzledb/plugins/store"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/store/kv/fdb"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/store/kv/memdb"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/store/kvcache/ristretto"
	"github.com/cybergarage/puzzledb-go/puzzledb/store"
	"github.com/cybergarage/puzzledb-go/puzzledb/store/kv"
)

// commitHookStore calls a function after each commit of a write transaction.
type commitHookStore struct {
	kv.Store
	afterCommit func()
}

type commitHookTransaction struct {
	kv.Transaction
	store *commitHookStore
}

func (s *commitHookStore) Transact(write bool) (kv.Transaction, error) {
	txn, err := s.Store.Transact(write)
	if err != nil || !write {
		return txn, err
	}
	return &commitHookTransaction{Transaction: txn, store: s}, nil
}

func (txn *commitHookTransaction) Commit() error {
	err := txn.Transaction.Commit()
	if txn.store.afterCommit != nil {
		txn.store.afterCommit()
	}
	return err
}

func newNodeStore(kvStore kv.Store) *plugin.Store {
	s := plugin.NewStoreWith(kvStore)
	s.SetKeyCoder(tuple.NewCoder())
	s.SetDocumentCoder(cbor.NewCoder())
	return s
}

func newMemdbStore(t *testing.T) kv.Store {
	t.Helper()
	s := memdb.NewStore()
	s.SetKeyCoder(tuple.NewCoder())
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Stop() })
	return s
}

// createDatabase creates an empty database which is removed after the test.
func createDatabase(t *testing.T, s *plugin.Store, name string) {
	t.Helper()
	ctx := context.NewContext()
	_ = s.RemoveDatabase(ctx, name)
	if err := s.CreateDatabase(ctx, name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.RemoveDatabase(ctx, name) })
}

func hasObject(t *testing.T, s *plugin.Store, name string, key document.Key) bool {
	t.Helper()
	ctx := context.NewContext()
	db, err := s.LookupDatabase(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	txn, err := db.Transact(false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = txn.Cancel(ctx) }()
	rs, err := txn.FindObjects(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()
	return rs.Next()
}

// TestTransactDroppedDatabase checks that a write transaction does not begin
// when another node has dropped the database after it was looked up.
func TestTransactDroppedDatabase(t *testing.T) {
	const dbName = "droppeddb"

	ctx := context.NewContext()
	kvStore := newMemdbStore(t)
	node1, node2 := newNodeStore(kvStore), newNodeStore(kvStore)

	createDatabase(t, node1, dbName)
	db, err := node2.LookupDatabase(ctx, dbName)
	if err != nil {
		t.Fatal(err)
	}
	if err := node1.RemoveDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}

	txn, err := db.Transact(true)
	if err == nil {
		_ = txn.Cancel(ctx)
	}
	if !errors.Is(err, store.ErrNotExist) {
		t.Errorf("Transact() = %v, want %v", err, store.ErrNotExist)
	}
}

// TestTransactErasesStaleCache checks that a node with an old cached definition
// finds out that the database is dropped, even if no message has arrived.
func TestTransactErasesStaleCache(t *testing.T) {
	const dbName = "stalecachedb"

	ctx := context.NewContext()
	kvStore := newMemdbStore(t)
	node1 := newNodeStore(kvStore)

	cache, ok := ristretto.NewStoreWith(kvStore).(*ristretto.Store)
	if !ok {
		t.Fatal("invalid cache store")
	}
	if err := cache.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cache.Stop() })
	cache.EnableDatabaseCache()
	node2 := newNodeStore(cache)

	createDatabase(t, node1, dbName)
	if _, err := node2.LookupDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}
	cache.Cache.Wait()
	if err := node1.RemoveDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}

	db, err := node2.LookupDatabase(ctx, dbName)
	if err != nil {
		t.Fatalf("the database is not cached: %v", err)
	}
	txn, err := db.Transact(true)
	if err == nil {
		_ = txn.Cancel(ctx)
	}
	if !errors.Is(err, store.ErrNotExist) {
		t.Errorf("Transact() = %v, want %v", err, store.ErrNotExist)
	}
	if _, err := node2.LookupDatabase(ctx, dbName); !errors.Is(err, store.ErrNotExist) {
		t.Errorf("LookupDatabase() = %v, want %v", err, store.ErrNotExist)
	}
}

// TestRemoveDatabaseLeavesNoObject checks that another node cannot write an
// object between the steps of a drop. The object would reappear when the
// database is created again.
func TestRemoveDatabaseLeavesNoObject(t *testing.T) {
	const dbName = "atomicdropdb"

	ctx := context.NewContext()
	kvStore := newMemdbStore(t)
	hookStore := &commitHookStore{Store: kvStore, afterCommit: nil}
	node1, node2 := newNodeStore(hookStore), newNodeStore(kvStore)
	key := document.NewKeyWith(dbName, "key")

	createDatabase(t, node1, dbName)
	hookStore.afterCommit = func() {
		db, err := node2.LookupDatabase(ctx, dbName)
		if err != nil {
			return
		}
		txn, err := db.Transact(true)
		if err != nil {
			return
		}
		if err := txn.InsertObject(ctx, key, "value"); err != nil {
			t.Error(err)
		}
		if err := txn.Commit(ctx); err != nil {
			t.Error(err)
		}
	}
	if err := node1.RemoveDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}
	hookStore.afterCommit = nil

	if err := node1.CreateDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}
	if hasObject(t, node1, dbName, key) {
		t.Error("the new database has an object of the dropped one")
	}
}

// TestCommitConflictsWithDrop checks on FoundationDB that a write transaction
// fails to commit when the database is dropped after the transaction began.
func TestCommitConflictsWithDrop(t *testing.T) {
	const dbName = "conflictdb"

	ctx := context.NewContext()
	kvStore := fdb.NewStoreWith(tuple.NewCoder())
	if err := kvStore.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = kvStore.Stop() })
	node1, node2 := newNodeStore(kvStore), newNodeStore(kvStore)
	key := document.NewKeyWith(dbName, "key")

	createDatabase(t, node1, dbName)
	db, err := node2.LookupDatabase(ctx, dbName)
	if err != nil {
		t.Fatal(err)
	}
	txn, err := db.Transact(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := txn.InsertObject(ctx, key, "value"); err != nil {
		t.Fatal(err)
	}
	if err := node1.RemoveDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}
	if err := txn.Commit(ctx); err == nil {
		t.Error("the write was committed into the dropped database")
	}

	if err := node1.CreateDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}
	if hasObject(t, node1, dbName, key) {
		t.Error("the new database has an object of the dropped one")
	}
}
