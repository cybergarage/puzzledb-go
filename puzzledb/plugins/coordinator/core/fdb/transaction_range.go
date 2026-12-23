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
	"github.com/apple/foundationdb/bindings/go/src/fdb"
	"github.com/cybergarage/go-concord/concord/store"
	"github.com/cybergarage/puzzledb-go/puzzledb/coordinator"
)

type rangeResultSet struct {
	coordinator.KeyCoder
	fdb.RangeResult
	obj coordinator.Object
	*fdb.RangeIterator
	offset uint
	limit  uint
	nRead  uint
	err    error
}

func newRangeResultSet(coder coordinator.KeyCoder, rs fdb.RangeResult, offset uint, limit uint) coordinator.ResultSet {
	return &rangeResultSet{
		KeyCoder:      coder,
		RangeResult:   rs,
		RangeIterator: rs.Iterator(),
		offset:        offset,
		limit:         limit,
		nRead:         0,
		obj:           nil,
		err:           nil,
	}
}

func (rs *rangeResultSet) Next() bool {
	if store.NoLimit < rs.limit && uint(rs.limit) <= rs.nRead {
		return false
	}

	for rs.nRead < rs.offset {
		if !rs.RangeIterator.Advance() {
			return false
		}
		_, err := rs.RangeIterator.Get()
		if err != nil {
			rs.err = err
			return false
		}
		rs.nRead++
	}

	if !rs.RangeIterator.Advance() {
		return false
	}
	irs, err := rs.RangeIterator.Get()
	if err != nil {
		rs.err = err
		return false
	}
	rs.nRead++

	key, err := rs.DecodeKey(irs.Key)
	if err != nil {
		rs.err = err
		return false
	}
	rs.obj = coordinator.NewObjectWith(key, irs.Value)
	return true
}

func (rs *rangeResultSet) Object() (coordinator.Object, error) {
	return rs.obj, nil
}

// Err returns the error, if any, that was encountered during iteration.
func (rs *rangeResultSet) Err() error {
	return rs.err
}

// Scan returns the result set for the specified key.
func (txn *transaction) Scan(key coordinator.Key, opts ...coordinator.Option) (coordinator.ResultSet, error) {
	keyBytes, err := txn.KeyCoder.EncodeKey(key)
	if err != nil {
		return nil, err
	}
	r, err := fdb.PrefixRange(fdb.Key(keyBytes))
	if err != nil {
		return nil, err
	}

	offset := uint(0)
	limit := uint(0)
	reverseOrder := false
	for _, opt := range opts {
		switch v := opt.(type) {
		case store.Offset:
			offset = uint(v)
		case store.Limit:
			limit = uint(v)
		case store.Order:
			if v == store.OrderDesc {
				reverseOrder = true
			}
		}
	}
	ro := fdb.RangeOptions{
		Limit:   0,
		Mode:    fdb.StreamingModeIterator,
		Reverse: reverseOrder,
	}
	rs := txn.Transaction.GetRange(r, ro)
	return newRangeResultSet(txn.KeyCoder, rs, offset, limit), nil
}

// Close closes the result set and releases any resources.
func (rs *rangeResultSet) Close() error {
	return nil
}
