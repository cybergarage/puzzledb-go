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
	"testing"

	"github.com/cybergarage/puzzledb-go/puzzledb/store/kv"
)

var errRead = errors.New("read error")

// failedResultSet is a key-value result set whose first read fails.
type failedResultSet struct {
	kv.ResultSet
}

func (rs *failedResultSet) Next() bool { return false }

func (rs *failedResultSet) Err() error { return errRead }

// TestIndexResultSetError checks that a failed index scan is not reported as an empty result.
func TestIndexResultSetError(t *testing.T) {
	rs := newIndexResultSet(nil, nil, nil, nil, &failedResultSet{ResultSet: nil})
	if rs.Next() {
		t.Error("Next() = true, want false")
	}
	if err := rs.Err(); !errors.Is(err, errRead) {
		t.Errorf("Err() = %v, want %v", err, errRead)
	}
}
