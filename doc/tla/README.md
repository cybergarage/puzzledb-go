# Schema Cache Model

[SchemaCache.tla](SchemaCache.tla) is a PlusCal/TLA+ model of how a query uses a database definition while another node creates or drops the database. It covers the definition cache of each node, the coordinator messages which erase it, and the transactions of the store.

A query first looks up the definition in one transaction, through the cache, and then writes documents in another transaction. The model asks whether the definition is still current when the documents are committed.

| `Algorithm` | Lookup | Check in the write transaction |
| --- | --- | --- |
| `Current` (d4b3929 with the fixes of [#39](https://github.com/cybergarage/puzzledb-go/pull/39)) | cache, then store | none |
| `NoCache` | store | none |
| `Validate` (proposed) | cache, then store | reads the definition again, and starts over if it has changed |

`Drop` selects whether `DROP DATABASE` removes the documents and the definition in two transactions, as the current code does, or in one. `Conflicts` selects whether the store rejects a commit when a key that the transaction has read was changed.

## Invariants

- `NoStaleWrite`: no documents are committed under a definition which is not the current one.
- `NoOrphan`: all stored documents belong to the current definition. Documents left behind by a drop reappear when the database is created again.
- `CacheSettles`: when all messages are delivered and nothing is running, no cache holds an old definition.

## Results

Checked with TLC 1.7.4.

| Configuration | Nodes | Result |
| --- | --- | --- |
| `current-write` | 2 | `NoStaleWrite` violated |
| `current-late-fill` | 2 | `CacheSettles` violated, with no lost message |
| `current-aborted-create` | 2 | `CacheSettles` violated |
| `nocache-write` | 2 | `NoStaleWrite` violated |
| `validate-two-txn-drop` | 2 | `NoOrphan` violated |
| `validate-no-conflicts` | 2 | `NoStaleWrite` violated |
| `validate` | 2 | no error |
| `validate-3nodes` | 3 | no error |

`validate` and `validate-3nodes` include one lost message and one creation which fails to commit. They drop the database in one transaction. The database is created up to three times in `validate`, and up to twice in the other configurations.

The results lead to three conclusions:

1. Reliable messages are not enough. `current-late-fill` fails although every message is delivered.
2. The cache is not the only cause. `nocache-write` fails too, because the lookup and the write are separate transactions.
3. The fix needs three parts: the write transaction reads the definition, a drop removes everything in one transaction, and the store detects conflicts. The messages then only make a node notice a change earlier.

### Cache filled after the message (`current-late-fill`)

1. `n1` creates the database. A query on `n2` reads the definition from the store.
2. `n1` drops the database. `n2` receives the message and erases its cache.
3. The query on `n2` puts the definition that it has read into the cache. No other message will erase it.

### Write without the cache (`nocache-write`)

1. A query on `n1` reads the definition and begins the write transaction.
2. `n2` drops the database.
3. The query commits its documents. The transaction has not read the definition, so the store sees no conflict.

### Drop in two transactions (`validate-two-txn-drop`)

1. `n2` removes the documents in the first transaction of the drop.
2. A query on `n1` finds that the definition is still there, and commits its documents.
3. `n2` removes the definition in the second transaction. The documents stay.

## What the model does not cover

The results hold within the bounds above. The model has one database and only covers writes. The Redis and MongoDB plugins write in this way. The SQL plugins also read the collection definition in the write transaction, which this model leaves out. It also does not cover `ALTER TABLE`, commits which return an error although they are applied, `CREATE` failing because of an old cache entry, or whether a query which starts over eventually finishes. It does not prove that the Go code matches the model.

Every creation has its own definition in the model. PuzzleDB stores no such ID today, so two databases which are created with the same name and options cannot be told apart.

## Running

Download `tla2tools.jar` from the [TLA+ releases](https://github.com/tlaplus/tlaplus/releases/tag/v1.7.4), and run:

```
TLA2TOOLS=/path/to/tla2tools.jar ./check.sh
```

The script fails if a configuration does not give the expected result, including the expected violations. After editing the PlusCal algorithm, translate it again with `java -cp tla2tools.jar pcal.trans -nocfg SchemaCache.tla`.
