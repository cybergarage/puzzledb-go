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
	"github.com/cybergarage/puzzledb-go/puzzledb/cluster"
	"github.com/cybergarage/puzzledb-go/puzzledb/document"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins"
)

// Service represents a coordinator service. The coordination is provided by go-concord.
type Service interface {
	concord.Service
	plugins.Service
	// SetKeyCoder sets the key coder. It must be called before the service is started.
	SetKeyCoder(coder document.KeyCoder)
	// SetNode sets the node of the coordinator. It must be called before the service
	// is started, and before any other method of the node is called.
	SetNode(node cluster.Node)
}
