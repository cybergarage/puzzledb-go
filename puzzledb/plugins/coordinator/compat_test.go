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
	"encoding/hex"
	"reflect"
	"testing"
	"time"

	"github.com/cybergarage/go-cbor/cbor"
	"github.com/cybergarage/go-concord/concord/coordinator"
	"github.com/cybergarage/puzzledb-go/puzzledb/cluster"
	"github.com/cybergarage/puzzledb-go/puzzledb/document"
	"github.com/cybergarage/puzzledb-go/puzzledb/plugins/coder/key/tuple"
	"github.com/google/uuid"
)

// TestStoredFormat checks that go-concord uses the same stored format as the former
// coordinator of PuzzleDB, so that nodes of both versions can share a store.
// The keys and the former objects were written by the coordinator at d4b39299.
func TestStoredFormat(t *testing.T) {
	const testClock = 258

	node := cluster.NewNode()
	node.SetID(uuid.MustParse("00112233-4455-6677-8899-aabbccddeeff"))
	node.SetHost("host1")
	node.SetClock(testClock)
	node.SetTimestamp(time.Unix(1700000000, 0).UTC())
	node.SetStatus(cluster.NodeUp)

	msg, err := coordinator.NewMessageWith(
		coordinator.DatabaseMessage,
		coordinator.DeletedEvent,
		&struct{ Database string }{"db1"})
	if err != nil {
		t.Fatal(err)
	}
	msgObj, err := coordinator.NewMessageObjectWith(msg, node, testClock)
	if err != nil {
		t.Fatal(err)
	}

	keys := []struct {
		name string
		key  coordinator.Key
		want string
	}{
		{"message", coordinator.NewMessageKeyWith(msg, testClock), "014d1100160102"},
		{"node", coordinator.NewNodeKeyWith(node), "01531100154e0270757a7a6c656462000230303131323233332d343435352d363637372d383839392d61616262636364646565666600"},
	}
	for _, test := range keys {
		t.Run(test.name+" key", func(t *testing.T) {
			got, err := tuple.NewCoder().EncodeKey(document.Key(test.key))
			if err != nil {
				t.Fatal(err)
			}
			if hex.EncodeToString(got) != test.want {
				t.Errorf("got %x, want %s", got, test.want)
			}
		})
	}

	// The order of the fields in the encoded objects is not fixed, so the former
	// bytes are decoded and compared.

	objs := []struct {
		name   string
		former string
		obj    any
		want   any
	}{
		{
			"message",
			"a76646726f6d49449000111822183318441855186618771888189918aa18bb18cc18dd18ee18ff6b46726f6d436c75737465726870757a7a6c6564626846726f6d486f737465686f737431684d7367436c6f636b1b0000000000000102674d73675479706518446745767454797065184f68456e6342797465734ea168446174616261736563646231",
			coordinator.NewMessageObject(),
			msgObj,
		},
		{
			"node",
			"a6624944782430303131323233332d343435352d363637372d383839392d61616262636364646565666667436c75737465726870757a7a6c65646264486f737465686f73743165436c6f636b1b00000000000001026454696d65c074323032332d31312d31345432323a31333a32305a66537461747573627570",
			coordinator.NewNodeObject(),
			coordinator.NewNodeObjectWith(node),
		},
	}
	for _, test := range objs {
		t.Run(test.name+" object", func(t *testing.T) {
			former, err := hex.DecodeString(test.former)
			if err != nil {
				t.Fatal(err)
			}
			if err := cbor.UnmarshalTo(former, test.obj); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(test.obj, test.want) {
				t.Errorf("got %v, want %v", test.obj, test.want)
			}
			// No field is added or removed.
			now, err := cbor.Marshal(test.want)
			if err != nil {
				t.Fatal(err)
			}
			if len(now) != len(former) {
				t.Errorf("the encoded size is %d bytes, want %d", len(now), len(former))
			}
		})
	}
}
