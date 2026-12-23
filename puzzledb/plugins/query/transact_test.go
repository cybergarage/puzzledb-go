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

package query

import (
	"errors"
	"testing"

	"github.com/cybergarage/puzzledb-go/puzzledb/context"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/document/cbor"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/key/tuple"
	docStore "github.com/cybergarage/puzzledb-go/puzzledb/plugins/store"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/store/kv/memdb"
	"github.com/cybergarage/puzzledb-go/puzzledb/store"
)

// TestTransactDatabaseRetriesAfterDrop checks that a query plugin which creates
// databases on demand starts over when the database is dropped after the lookup.
func TestTransactDatabaseRetriesAfterDrop(t *testing.T) {
	const dbName = "retrydb"

	ctx := context.NewContext()
	kvStore := memdb.NewStore()
	kvStore.SetKeyCoder(tuple.NewCoder())
	if err := kvStore.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = kvStore.Stop() }()
	s := docStore.NewStoreWith(kvStore)
	s.SetKeyCoder(tuple.NewCoder())
	s.SetDocumentCoder(cbor.NewCoder())

	tests := []struct {
		name    string
		drops   int
		lookups int
		err     error
	}{
		{"no drop", 0, 1, nil},
		{"dropped once", 1, 2, nil},
		{"always dropped", maxTransactAttempts, maxTransactAttempts, store.ErrNotExist},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			lookups := 0
			lookup := func() (store.Database, error) {
				lookups++
				if _, err := s.LookupDatabase(ctx, dbName); err != nil {
					if err := s.CreateDatabase(ctx, dbName); err != nil {
						return nil, err
					}
				}
				db, err := s.LookupDatabase(ctx, dbName)
				if err == nil && lookups <= test.drops {
					err = s.RemoveDatabase(ctx, dbName)
				}
				return db, err
			}
			txn, err := TransactDatabase(lookup, true)
			if !errors.Is(err, test.err) {
				t.Errorf("TransactDatabase() = %v, want %v", err, test.err)
			}
			if err == nil {
				_ = txn.Cancel(ctx)
			}
			if lookups != test.lookups {
				t.Errorf("lookups = %d, want %d", lookups, test.lookups)
			}
		})
	}
}
