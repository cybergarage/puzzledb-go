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

// Package cluster provides the cluster types of go-concord to PuzzleDB.
package cluster

import (
	"github.com/cybergarage/go-concord/concord/cluster"
)

const (
	// DefaultClusterName is the default cluster name.
	DefaultClusterName = "puzzledb"
)

// Cluster represents a cluster.
type Cluster = cluster.Cluster

// Node represents a cluster node.
type Node = cluster.Node

// Clock represents a logical clock.
type Clock = cluster.Clock

// NodeStatus represents a node status.
type NodeStatus = cluster.NodeStatus

const (
	NodeUnknown     = cluster.NodeUnknown
	NodeIdle        = cluster.NodeIdle
	NodeJoining     = cluster.NodeJoining
	NodeUp          = cluster.NodeUp
	NodeDown        = cluster.NodeDown
	NodeLeaving     = cluster.NodeLeaving
	NodeExiting     = cluster.NodeExiting
	NodeRemoved     = cluster.NodeRemoved
	NodeAborted     = cluster.NodeAborted
	NodeUnreachable = cluster.NodeUnreachable
)

// NewNode returns a new node which belongs to the default cluster.
func NewNode() Node {
	node := cluster.NewNode()
	node.SetCluster(DefaultClusterName)
	return node
}
