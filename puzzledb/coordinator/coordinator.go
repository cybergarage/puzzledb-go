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

// Package coordinator provides the coordinator types of go-concord to PuzzleDB.
package coordinator

import (
	"github.com/cybergarage/go-concord/concord/coordinator"
	"github.com/cybergarage/go-concord/concord/document"
	"github.com/cybergarage/go-concord/concord/store"
)

// Coordinator represents a coordinator.
type Coordinator = coordinator.Coordinator

// Observer represents an observer which receives the messages of the other nodes.
type Observer = coordinator.Observer

// Message represents a coordinator message.
type Message = coordinator.Message

// MessageType represents a message type.
type MessageType = coordinator.MessageType

// EventType represents a message event type.
type EventType = coordinator.EventType

const (
	ObjectMessage     = coordinator.ObjectMessage
	DatabaseMessage   = coordinator.DatabaseMessage
	CollectionMessage = coordinator.CollectionMessage
	UserMessage       = coordinator.UserMessage
)

const (
	CreatedEvent = coordinator.CreatedEvent
	UpdatedEvent = coordinator.UpdatedEvent
	DeletedEvent = coordinator.DeletedEvent
)

// Key represents a key of the coordinator store.
type Key = document.Key

// KeyCoder represents a key coder of the coordinator store.
type KeyCoder = document.KeyCoder

// Object represents an object of the coordinator store.
type Object = store.Object

// ResultSet represents a result set of the coordinator store.
type ResultSet = store.ResultSet

// Transaction represents a transaction of the coordinator store.
type Transaction = store.Transaction

// Store represents a coordinator store. See the store requirements in
// doc/coordinator-concept.md before adding a new store.
type Store = store.Store

// Option represents a scan option.
type Option = store.Option

// ErrNotExist is returned when the specified key does not exist.
var ErrNotExist = coordinator.ErrNotExist

// NewMessageWith returns a new message with the specified type, event, and object.
func NewMessageWith(t MessageType, e EventType, obj any) (Message, error) {
	return coordinator.NewMessageWith(t, e, obj)
}

// NewKeyWith returns a new key with the specified elements.
func NewKeyWith(elems ...any) Key {
	return document.NewKeyWith(elems...)
}

// NewObjectWith returns a new object with the specified key and encoded value.
func NewObjectWith(key Key, bytes []byte) Object {
	return document.NewObjectWith(key, bytes)
}

// NewObjectFrom returns a new object with the specified key and value.
func NewObjectFrom(key Key, val any) (Object, error) {
	return document.NewObjectFrom(key, val)
}

// NewKeyNotExistError returns a new error for the key which does not exist.
func NewKeyNotExistError(key Key) error {
	return coordinator.NewKeyNotExistError(key)
}
