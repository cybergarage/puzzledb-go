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

package coordinator

import (
	"github.com/cybergarage/go-concord/concord"
	concord_plugins "github.com/cybergarage/go-concord/concord/plugins"
	"github.com/cybergarage/puzzledb-go/puzzledb/cluster"
	"github.com/cybergarage/puzzledb-go/puzzledb/config"
	"github.com/cybergarage/puzzledb-go/puzzledb/document"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coordinator/core"
)

// serviceImpl runs a go-concord service on a coordinator store of PuzzleDB.
type serviceImpl struct {
	concord.Service
	store core.CoordinatorService
}

// NewServiceWith returns a new coordinator service with the specified store.
func NewServiceWith(store core.CoordinatorService) Service {
	service := &serviceImpl{
		Service: nil,
		store:   store,
	}
	service.SetNode(cluster.NewNode())
	return service
}

// SetConfig sets the specified config.
func (service *serviceImpl) SetConfig(config config.Config) {
	service.store.SetConfig(config)
}

// ServiceType returns the plug-in service type.
func (service *serviceImpl) ServiceType() plugins.ServiceType {
	return service.store.ServiceType()
}

// SetKeyCoder sets the key coder.
func (service *serviceImpl) SetKeyCoder(coder document.KeyCoder) {
	service.store.SetKeyCoder(coder)
}

// SetNode sets the node of the coordinator.
func (service *serviceImpl) SetNode(node cluster.Node) {
	// NOTE: NewService() returns an error only when the store is not set.
	concordService, err := concord_plugins.NewService(
		concord_plugins.WithServiceName(service.store.ServiceName()),
		concord_plugins.WithServiceStore(service.store),
		concord_plugins.WithServiceNode(node),
	)
	if err != nil {
		panic(err)
	}
	service.Service = concordService
}
