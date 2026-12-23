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

package ristretto

import (
	"errors"
	"testing"

	"github.com/cybergarage/puzzledb-go/puzzledb/context"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/document/cbor"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/key/tuple"
	docStore "github.com/cybergarage/puzzledb-go/puzzledb/plugins/store"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/store/kv/memdb"
	"github.com/cybergarage/puzzledb-go/puzzledb/store"
	"github.com/cybergarage/puzzledb-go/puzzledbtest/plugins/store/kvcache"
)

func TestStore(t *testing.T) {
	kvcache.CacheStoreTest(t, NewStore(), memdb.NewStore(), tuple.NewCoder())
}

// TestRemoveErasesCache checks that a removed database is not read from the
// cache of the node that has removed it.
func TestRemoveErasesCache(t *testing.T) {
	const dbName = "removetest"

	ctx := context.NewContext()

	kvStore := memdb.NewStore()
	kvStore.SetKeyCoder(tuple.NewCoder())
	if err := kvStore.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = kvStore.Stop() }()

	cache := NewStoreWith(kvStore)
	if err := cache.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cache.Stop() }()
	cache.EnableDatabaseCache()

	docStore := docStore.NewStoreWith(cache)
	docStore.SetKeyCoder(tuple.NewCoder())
	docStore.SetDocumentCoder(cbor.NewCoder())

	if err := docStore.CreateDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}
	cache.(*Store).Cache.Wait()
	if err := docStore.RemoveDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}
	if _, err := docStore.LookupDatabase(ctx, dbName); !errors.Is(err, store.ErrNotExist) {
		t.Errorf("LookupDatabase() = %v, want %v", err, store.ErrNotExist)
	}
	if err := docStore.CreateDatabase(ctx, dbName); err != nil {
		t.Errorf("CreateDatabase() = %v", err)
	}
}
