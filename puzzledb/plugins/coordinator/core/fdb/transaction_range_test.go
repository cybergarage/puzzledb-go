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

package fdb

import (
	"testing"

	concord "github.com/cybergarage/go-concord/concord/coordinator"
	"github.com/cybergarage/go-concord/concord/store"
	"github.com/cybergarage/puzzledb-go/puzzledb/coordinator"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/key/tuple"
)

// TestScanError checks that a failed scan is not reported as an empty result.
func TestScanError(t *testing.T) {
	coord := NewCoordinator()
	coord.SetKeyCoder(tuple.NewCoder())
	if err := coord.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = coord.Stop() }()

	for _, opts := range [][]coordinator.Option{nil, {store.NewOffset(1)}} {
		txn, err := coord.Transact()
		if err != nil {
			t.Fatal(err)
		}
		rs, err := txn.Scan(concord.NewMessageScanKey(), opts...)
		if err != nil {
			t.Fatal(err)
		}
		// Reading from a canceled transaction fails.
		if err := txn.Cancel(); err != nil {
			t.Fatal(err)
		}
		if rs.Next() {
			t.Error("Next() = true, want false")
		}
		if rs.Err() == nil {
			t.Error("Err() = nil, want an error")
		}
	}
}
