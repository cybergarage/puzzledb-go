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
	"github.com/cybergarage/puzzledb-go/puzzledb/coordinator"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/document/cbor"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/key/tuple"
	docStore "github.com/cybergarage/puzzledb-go/puzzledb/plugins/store"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/store/kv/memdb"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/store/kvcache/ristretto"
	"github.com/cybergarage/puzzledb-go/puzzledb/store"
)

// TestDatabaseMessageErasesCache checks that a database message from another
// node erases the cached database.
func TestDatabaseMessageErasesCache(t *testing.T) {
	const dbName = "cachetest"

	ctx := context.NewContext()

	// The shared key-value store. The other node changes it directly.

	kvStore := memdb.NewStore()
	kvStore.SetKeyCoder(tuple.NewCoder())
	if err := kvStore.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = kvStore.Stop() }()

	otherStore := docStore.NewStoreWith(kvStore)
	otherStore.SetKeyCoder(tuple.NewCoder())
	otherStore.SetDocumentCoder(cbor.NewCoder())

	// This node reads the store through its cache.

	cache := ristretto.NewStore()
	cache.SetStore(kvStore)
	if err := cache.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cache.Stop() }()

	localStore := docStore.NewStoreWith(cache)
	localStore.SetKeyCoder(tuple.NewCoder())
	localStore.SetDocumentCoder(cbor.NewCoder())

	service := NewBaseService()
	service.SetStore(localStore)

	if err := otherStore.CreateDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}
	if _, err := localStore.LookupDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}
	cache.(*ristretto.Store).Cache.Wait()
	if err := otherStore.RemoveDatabase(ctx, dbName); err != nil {
		t.Fatal(err)
	}
	if _, err := localStore.LookupDatabase(ctx, dbName); err != nil {
		t.Fatalf("the database is not cached: %v", err)
	}

	msg, err := coordinator.NewMessageWith(
		coordinator.DatabaseMessage,
		coordinator.DeletedEvent,
		&DatabaseMessageObject{Database: dbName})
	if err != nil {
		t.Fatal(err)
	}
	service.OnMessageReceived(msg)

	if _, err := localStore.LookupDatabase(ctx, dbName); !errors.Is(err, store.ErrNotExist) {
		t.Errorf("LookupDatabase() = %v, want %v", err, store.ErrNotExist)
	}
}
