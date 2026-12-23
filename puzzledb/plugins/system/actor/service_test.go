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

package actor

import (
	"testing"

	"github.com/cybergarage/puzzledb-go/puzzledb/cluster"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/key/tuple"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coordinator"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coordinator/core/memdb"
)

// TestSetStatus checks that the stored node state has the new status.
func TestSetStatus(t *testing.T) {
	const testCluster = "actortest"

	coord := coordinator.NewServiceWith(memdb.NewCoordinator())
	coord.SetKeyCoder(tuple.NewCoder())
	coord.SetCluster(testCluster)
	if err := coord.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = coord.Stop() }()

	service := NewService()
	service.SetCoordinator(coord)

	tests := []struct {
		name string
		fn   func() error
		want cluster.NodeStatus
	}{
		{"start", service.Start, cluster.NodeUp},
		{"stop", service.Stop, cluster.NodeDown},
	}
	for _, test := range tests {
		if err := test.fn(); err != nil {
			t.Fatal(err)
		}
		state, err := coord.ClusterState(testCluster)
		if err != nil {
			t.Fatal(err)
		}
		if nodes := state.Nodes(); len(nodes) != 1 || nodes[0].Status() != test.want {
			t.Errorf("%s: stored nodes = %v, want one node with the status %v", test.name, nodes, test.want)
		}
	}
}
