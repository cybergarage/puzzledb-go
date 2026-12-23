// Copyright (C) 2024 The PuzzleDB Authors.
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

package sql

import (
	"github.com/cybergarage/puzzledb-go/puzzledb/store"
)

// bufferedResultSet is a result set whose documents are already read from the store.
type bufferedResultSet struct {
	docs []store.Document
	pos  int
}

// newBufferedResultSetFrom reads all documents of the specified result set, and closes it.
// The store cannot read more documents after the transaction is committed.
func newBufferedResultSetFrom(rs store.ResultSet) (store.ResultSet, error) {
	defer rs.Close()
	docs := []store.Document{}
	for rs.Next() {
		doc, err := rs.Document()
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	if err := rs.Err(); err != nil {
		return nil, err
	}
	return &bufferedResultSet{
		docs: docs,
		pos:  -1,
	}, nil
}

// Next moves the cursor forward next object from its current position.
func (rs *bufferedResultSet) Next() bool {
	if len(rs.docs) <= (rs.pos + 1) {
		return false
	}
	rs.pos++
	return true
}

// Document returns the current object in the result set.
func (rs *bufferedResultSet) Document() (store.Document, error) {
	if rs.pos < 0 || len(rs.docs) <= rs.pos {
		return nil, store.ErrNotExist
	}
	return rs.docs[rs.pos], nil
}

// Err returns the error, if any, that was encountered during iteration.
func (rs *bufferedResultSet) Err() error {
	return nil
}

// Close closes the result set and releases any resources.
func (rs *bufferedResultSet) Close() error {
	return nil
}
