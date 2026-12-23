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

package core

import (
	"errors"

	"github.com/cybergarage/puzzledb-go/puzzledb/coordinator"
	"github.com/cybergarage/puzzledb-go/puzzledb/document"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins"
)

var errNoKeyCoder = errors.New("key coder is not set")

// BaseCoordinator represents a base coordinator store. It is also the key coder of
// the store, and encodes keys with the key coder of PuzzleDB.
type BaseCoordinator struct {
	plugins.Config
	keyCoder document.KeyCoder
}

// NewBaseCoordinator returns a new base coordinator store.
func NewBaseCoordinator() *BaseCoordinator {
	return &BaseCoordinator{
		Config:   plugins.NewConfig(),
		keyCoder: nil,
	}
}

// ServiceType returns the plug-in service type.
func (coord *BaseCoordinator) ServiceType() plugins.ServiceType {
	return plugins.CoordinatorService
}

// SetKeyCoder sets the key coder.
func (coord *BaseCoordinator) SetKeyCoder(coder document.KeyCoder) {
	coord.keyCoder = coder
}

// EncodeKey returns the encoded bytes from the specified key if available, otherwise returns an error.
func (coord *BaseCoordinator) EncodeKey(key coordinator.Key) ([]byte, error) {
	if coord.keyCoder == nil {
		return nil, errNoKeyCoder
	}
	return coord.keyCoder.EncodeKey(document.Key(key))
}

// DecodeKey returns the decoded key from the specified bytes if available, otherwise returns an error.
func (coord *BaseCoordinator) DecodeKey(b []byte) (coordinator.Key, error) {
	if coord.keyCoder == nil {
		return nil, errNoKeyCoder
	}
	key, err := coord.keyCoder.DecodeKey(b)
	if err != nil {
		return nil, err
	}
	return coordinator.Key(key), nil
}
