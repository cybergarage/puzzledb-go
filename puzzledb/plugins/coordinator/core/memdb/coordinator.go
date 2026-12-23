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

package memdb

import (
	"github.com/cybergarage/go-concord/concord/plugins/memdb"
	"github.com/cybergarage/puzzledb-go/puzzledb/coordinator"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coordinator/core"
)

// Coordinator represents the in-memory coordinator store of go-concord.
type Coordinator struct {
	*core.BaseCoordinator
	coordinator.Store
}

// NewCoordinator returns a new in-memory coordinator store.
func NewCoordinator() core.CoordinatorService {
	base := core.NewBaseCoordinator()
	// NOTE: NewStore() returns an error only when the key coder is not set.
	store, err := memdb.NewStore(memdb.WithStoreKeyCoder(base))
	if err != nil {
		panic(err)
	}
	return &Coordinator{
		BaseCoordinator: base,
		Store:           store,
	}
}

// ServiceName returns the plug-in service name.
func (coord *Coordinator) ServiceName() string {
	return "memdb"
}
