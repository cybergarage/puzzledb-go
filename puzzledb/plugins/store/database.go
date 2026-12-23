// Copyright (C) 2022 The PuzzleDB Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package store

import (
	"errors"

	"github.com/cybergarage/puzzledb-go/puzzledb/document"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/store/kvcache"
	"github.com/cybergarage/puzzledb-go/puzzledb/store"
	"github.com/cybergarage/puzzledb-go/puzzledb/store/kv"
)

type database struct {
	name string
	kv.Store
	document.Coder
	document.KeyCoder
	store.DatabaseOptions
}

// Name returns the unique name.
func (db *database) Name() string {
	return db.name
}

// Options returns the database options.
func (db *database) Options() store.DatabaseOptions {
	return db.DatabaseOptions
}

// Transact begin a new transaction. A write transaction returns store.ErrNotExist
// if the database has been dropped since it was looked up.
func (db *database) Transact(write bool) (store.Transaction, error) {
	kvTx, err := db.Store.Transact(write)
	if err != nil {
		return nil, err
	}
	if write {
		if err := db.checkDefinition(kvTx); err != nil {
			return nil, errors.Join(err, kvTx.Cancel())
		}
	}
	return newTransaction(db, kvTx, db.Coder, db.KeyCoder)
}

// checkDefinition reads the database definition in the specified transaction, so
// that the store rejects the commit if another node drops the database meanwhile.
// It uses Scan because Get can return the definition from the local cache.
func (db *database) checkDefinition(kvTx kv.Transaction) error {
	key := newDatabaseKey(db.name)
	rs, err := kvTx.Scan(key)
	if err != nil {
		return err
	}
	defer rs.Close()
	if rs.Next() {
		return nil
	}
	if err := rs.Err(); err != nil {
		return err
	}

	// Erase the old definition so that the next lookup reads the store.
	if cacheStore, ok := db.Store.(kvcache.BaseCacheStore); ok {
		if err := cacheStore.EraseCache(key); err != nil {
			return err
		}
	}
	return store.NewErrDatabaseNotExist(db.name)
}

func newDatabaseKey(name string) kv.Key {
	return kv.NewKeyWith(kv.DatabaseKeyHeader, document.Key{name})
}
