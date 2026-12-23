// Copyright (C) 2024 The PuzzleDB Authors.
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

package sql

import (
	"fmt"
	"testing"
	"time"

	"github.com/cybergarage/go-sqltest/sqltest"
	"github.com/cybergarage/puzzledb-go/puzzledbtest"
)

// TestSelectOnFoundationDB checks that SELECT returns all rows when FoundationDB needs several
// reads to return them, and when it has to read them through a secondary index.
func TestSelectOnFoundationDB(t *testing.T) {
	const nRows = 200

	conf := puzzledbtest.NewConfig()
	for _, path := range [][]string{
		{"plugins", "store", "kv", "default"},
		{"plugins", "store", "document", "kv", "store"},
		{"plugins", "coordinator", "default"},
	} {
		if err := conf.SetConfigString(path, "fdb"); err != nil {
			t.Fatal(err)
		}
	}

	server := puzzledbtest.NewServerWithConfig(conf)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := server.Stop(); err != nil {
			t.Error(err)
		}
	}()

	dbName := fmt.Sprintf("selecttest%d", time.Now().UnixNano())

	client := sqltest.NewPostgresClient()
	client.SetPreparedStatementEnabled(false)
	if err := client.Open(); err != nil {
		t.Fatal(err)
	}
	if err := client.CreateDatabase(dbName); err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}

	client.SetDatabase(dbName)
	if err := client.Open(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := client.DropDatabase(dbName); err != nil {
			t.Error(err)
		}
		if err := client.Close(); err != nil {
			t.Error(err)
		}
	}()

	exec := func(query string) {
		t.Helper()
		rows, err := client.Query(query)
		if err != nil {
			t.Fatalf("%s: %s", query, err)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s: %s", query, err)
		}
		if err := rows.Close(); err != nil {
			t.Fatalf("%s: %s", query, err)
		}
	}

	exec("CREATE TABLE test (id INT PRIMARY KEY, name TEXT)")
	exec("CREATE INDEX name_idx ON test (name)")
	for n := range nRows {
		exec(fmt.Sprintf("INSERT INTO test (id, name) VALUES (%d, 'name%d')", n, n))
	}

	tests := []struct {
		query string
		want  int
	}{
		{"SELECT id FROM test", nRows},
		{"SELECT id FROM test WHERE name = 'name7'", 1},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rows, err := client.Query(tt.query)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			got := 0
			for rows.Next() {
				got++
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %d rows, want %d", got, tt.want)
			}
		})
	}
}
