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
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/apple/foundationdb/bindings/go/src/fdb"
	concord "github.com/cybergarage/go-concord/concord/coordinator"
	"github.com/cybergarage/puzzledb-go/puzzledb/coordinator"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/key/tuple"
	plugin "github.com/cybergarage/puzzledb-go/puzzledb/plugins/coordinator"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coordinator/core"
	fdb_coordinator "github.com/cybergarage/puzzledb-go/puzzledb/plugins/coordinator/core/fdb"
	memdb_coordinator "github.com/cybergarage/puzzledb-go/puzzledb/plugins/coordinator/core/memdb"
)

const (
	mailboxWait    = 4 * time.Second // more than two worker cycles (1.0-1.5s each)
	notCommitted   = 1020            // the FoundationDB error code of a conflict
	barrierTimeout = 3 * time.Second
)

// commitBarrier holds the commits of two nodes until both have scanned the
// mailbox and staged a message.
type commitBarrier struct {
	sync.Mutex
	arrived int
	open    chan struct{}
	errs    []error
}

func (b *commitBarrier) wait() {
	b.Lock()
	b.arrived++
	if b.arrived == 2 {
		close(b.open)
	}
	b.Unlock()
	select {
	case <-b.open:
	case <-time.After(barrierTimeout):
	}
}

// barrierStore is a coordinator store whose first commit with a write waits at the barrier.
type barrierStore struct {
	core.CoordinatorService
	barrier *commitBarrier
	once    sync.Once
}

func (s *barrierStore) Transact() (coordinator.Transaction, error) {
	txn, err := s.CoordinatorService.Transact()
	if err != nil {
		return nil, err
	}
	return &barrierTransaction{Transaction: txn, store: s, written: false}, nil
}

type barrierTransaction struct {
	coordinator.Transaction
	store   *barrierStore
	written bool
}

func (txn *barrierTransaction) Set(obj coordinator.Object) error {
	txn.written = true
	return txn.Transaction.Set(obj)
}

func (txn *barrierTransaction) Commit() error {
	first := false
	if txn.written {
		txn.store.once.Do(func() { first = true })
	}
	if !first {
		return txn.Transaction.Commit()
	}
	txn.store.barrier.wait()
	err := txn.Transaction.Commit()
	txn.store.barrier.Lock()
	defer txn.store.barrier.Unlock()
	txn.store.barrier.errs = append(txn.store.barrier.errs, err)
	return err
}

func startService(t *testing.T, store core.CoordinatorService, host string) (plugin.Service, *testObserver) {
	t.Helper()
	service := plugin.NewServiceWith(store)
	service.SetKeyCoder(tuple.NewCoder())
	service.SetHost(host)
	observer := newTestObserver()
	if err := service.AddObserver(observer); err != nil {
		t.Fatal(err)
	}
	if err := service.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = service.Stop() })
	return service, observer
}

func postValues(t *testing.T, service plugin.Service, values ...int) {
	t.Helper()
	for _, v := range values {
		msg, err := coordinator.NewMessageWith(coordinator.UserMessage, coordinator.CreatedEvent, &testMessage{Value: v})
		if err != nil {
			t.Fatal(err)
		}
		if err := service.PostMessage(msg); err != nil {
			t.Fatal(err)
		}
	}
}

func receivedValues(t *testing.T, observer *testObserver) []int {
	t.Helper()
	observer.Lock()
	defer observer.Unlock()
	values := make([]int, 0, len(observer.receivedMsgs))
	for _, msg := range observer.receivedMsgs {
		var m testMessage
		if err := msg.UnmarshalTo(&m); err != nil {
			t.Fatal(err)
		}
		values = append(values, m.Value)
	}
	return values
}

func countMessages(t *testing.T, service plugin.Service) int {
	t.Helper()
	txn, err := service.Transact()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = txn.Cancel() }()
	rs, err := txn.Scan(concord.NewMessageScanKey())
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for rs.Next() {
		n++
	}
	if err := rs.Err(); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestMailbox checks that two nodes on one host receive all messages of each other.
func TestMailbox(t *testing.T) {
	tests := []struct {
		name     string
		newStore func() core.CoordinatorService
	}{
		{"memdb", memdb_coordinator.NewCoordinator},
		{"fdb", fdb_coordinator.NewCoordinator},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			a, gotA := startService(t, test.newStore(), "host1")
			b, gotB := startService(t, test.newStore(), "host1")
			before := countMessages(t, a)

			postValues(t, a, 1, 2, 3)
			time.Sleep(mailboxWait)
			postValues(t, a, 4)
			postValues(t, b, 5)
			time.Sleep(mailboxWait)

			if v := receivedValues(t, gotA); !slices.Equal(v, []int{5}) {
				t.Errorf("a received %v, want [5]", v)
			}
			if v := receivedValues(t, gotB); !slices.Equal(v, []int{1, 2, 3, 4}) {
				t.Errorf("b received %v, want [1 2 3 4]", v)
			}
			if n := countMessages(t, a) - before; n != 5 {
				t.Errorf("the mailbox has %d new messages, want 5", n)
			}
		})
	}
}

// TestMailboxConflict checks that FoundationDB rejects one of two transactions
// which have scanned the same mailbox, and that both messages are delivered.
func TestMailboxConflict(t *testing.T) {
	barrier := &commitBarrier{open: make(chan struct{})}
	newStore := func() core.CoordinatorService {
		return &barrierStore{CoordinatorService: fdb_coordinator.NewCoordinator(), barrier: barrier}
	}
	a, gotA := startService(t, newStore(), "host1")
	b, gotB := startService(t, newStore(), "host1")
	before := countMessages(t, a)

	postValues(t, a, 1)
	postValues(t, b, 2)
	time.Sleep(barrierTimeout + mailboxWait)

	barrier.Lock()
	arrived, errs := barrier.arrived, slices.Clone(barrier.errs)
	barrier.Unlock()
	if arrived != 2 || len(errs) != 2 {
		t.Fatalf("%d nodes reached the barrier and %d commits returned, want 2 and 2", arrived, len(errs))
	}
	conflicts := 0
	for _, err := range errs {
		var fdbErr fdb.Error
		switch {
		case err == nil:
		case errors.As(err, &fdbErr) && fdbErr.Code == notCommitted:
			conflicts++
		default:
			t.Errorf("Commit() = %v", err)
		}
	}
	if conflicts != 1 {
		t.Errorf("%d commits were rejected by a conflict, want 1", conflicts)
	}

	if v := receivedValues(t, gotA); !slices.Equal(v, []int{2}) {
		t.Errorf("a received %v, want [2]", v)
	}
	if v := receivedValues(t, gotB); !slices.Equal(v, []int{1}) {
		t.Errorf("b received %v, want [1]", v)
	}
	if n := countMessages(t, a) - before; n != 2 {
		t.Errorf("the mailbox has %d new messages, want 2", n)
	}
}
