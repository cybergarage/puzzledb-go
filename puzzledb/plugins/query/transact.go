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

	"github.com/cybergarage/puzzledb-go/puzzledb/store"
)

const maxTransactAttempts = 3

// TransactDatabase looks up a database and begins a transaction on it. It starts
// over if the database has been dropped after the lookup. The lookup function is
// expected to create the database if it does not exist.
func TransactDatabase(lookup func() (store.Database, error), write bool) (store.Transaction, error) {
	var lastErr error
	for range maxTransactAttempts {
		db, err := lookup()
		if err != nil {
			return nil, err
		}
		txn, err := db.Transact(write)
		if err == nil {
			return txn, nil
		}
		if !errors.Is(err, store.ErrNotExist) {
			return nil, err
		}
		lastErr = err
	}
	return nil, lastErr
}
