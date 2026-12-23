# Coordinator Concept

In distributed mode, PuzzleDB runs as multiple instances which share one transactional key-value store. The coordinator is a thin layer on that store: it tells the other instances about changes which affect what they keep in memory. It is a library inside each instance, not a separate service.

<figure>
<img src="img/architecture.png" alt="architecture" />
</figure>

The coordinator does not run a consensus protocol. Agreement, replication, and durability come from the store, such as FoundationDB. This is the main difference from general coordination services such as ZooKeeper, etcd, and Consul.

## What PuzzleDB Uses

The scope of the coordinator is what PuzzleDB needs today:

<table>
<colgroup>
<col style="width: 25%" />
<col style="width: 25%" />
<col style="width: 25%" />
<col style="width: 25%" />
</colgroup>
<thead>
<tr>
<th style="text-align: left;">Function</th>
<th style="text-align: left;">Written by</th>
<th style="text-align: left;">Read by</th>
<th style="text-align: left;">Status</th>
</tr>
</thead>
<tbody>
<tr>
<td style="text-align: left;"><p>Database and collection messages</p></td>
<td style="text-align: left;"><p>SQL plugins (MySQL, PostgreSQL) after CREATE, ALTER, and DROP</p></td>
<td style="text-align: left;"><p>All query plugins, to erase cached definitions</p></td>
<td style="text-align: left;"><p>In use</p></td>
</tr>
<tr>
<td style="text-align: left;"><p>Node state</p></td>
<td style="text-align: left;"><p>Actor service at start and stop, and the coordinator after it exchanges messages</p></td>
<td style="text-align: left;"><p>Nothing. The gRPC health check uses the local status</p></td>
<td style="text-align: left;"><p>Recorded only</p></td>
</tr>
<tr>
<td style="text-align: left;"><p>State objects of other types</p></td>
<td style="text-align: left;"><p>Nothing</p></td>
<td style="text-align: left;"><p>Nothing</p></td>
<td style="text-align: left;"><p>API only</p></td>
</tr>
<tr>
<td style="text-align: left;"><p>Object and user messages</p></td>
<td style="text-align: left;"><p>Nothing</p></td>
<td style="text-align: left;"><p>Nothing</p></td>
<td style="text-align: left;"><p>API only</p></td>
</tr>
<tr>
<td style="text-align: left;"><p>Job records</p></td>
<td style="text-align: left;"><p>Nothing</p></td>
<td style="text-align: left;"><p>Nothing</p></td>
<td style="text-align: left;"><p>Key header only</p></td>
</tr>
</tbody>
</table>

Redis and MongoDB plugins create databases on demand without posting a message.

The following functions are out of scope: leader election, distributed locks, leases, watches, failure detection, and configuration management. The etcd coordinator is an unfinished stub and is not loaded.

## Guarantees

The coordinator is designed to provide the following guarantees when the store meets the requirements below:

- **Order**: all messages in the store have one total order, and an instance receives them in that order.

- **At least once**: a message which is committed to the store is delivered to every other running instance. It can be delivered more than once, so receivers must be idempotent.

- **Polling**: an instance reads new messages about every 1 to 1.5 seconds. There is no upper bound on the delay.

It does not guarantee the following:

- An instance which starts later does not receive older messages. It starts with an empty cache, so it does not need them.

- A message is posted after the change which it describes is committed, in a separate transaction. It is lost if the instance stops in between.

- A message says nothing about whether a cached definition is current when it is used.

- A database which is dropped and created again with the same name is not told apart from the old one, because the definition has no ID. A query which looked up the old database can write to the new one. This case is out of scope for now.

**A message is therefore a hint to refresh a cache early. Correctness must not depend on it.** A transaction which depends on a database or collection definition must read that definition, or its version, in the same transaction.

This costs one more read in each write transaction. PuzzleDB accepts the lower write throughput and puts consistency first.

## Store Requirements

The coordinator store must provide:

- Transactions which write several keys atomically.

- Serializable transactions. The store runs them one at a time, or rejects a commit if another transaction has changed a key or a scanned range that the transaction has read. Snapshot isolation or last-writer-wins is not enough.

- Range scans in key order, in both directions.

- Read errors which are reported to the caller, and not as an empty or a shorter result.

- The same data for all instances. The memdb coordinator only works within one process, so it must not be combined with a distributed store.

A commit can return an error although the store has applied it. The coordinator then posts the messages again, which is why messages can be duplicated.

## Known Limitations

The current implementation does not meet the design above in the following points:

- Messages can be skipped or overwritten, because the logical clock is used both as the message number and as the read position.

- The definition of a database is read in a different transaction from the one which uses it.

- The recorded node state is one step behind, because it is stored before the status is changed. Records of stopped instances are not removed.

- Messages are never removed from the store.

- PuzzleDB does not reject a memdb coordinator combined with a distributed store.

## References

- Coordinator Services

  - [The Chubby lock service for loosely-coupled distributed systems](https://research.google/pubs/pub41344/)

  - [Apache ZooKeeper](https://zookeeper.apache.org/)

  - [Consul by HashiCorp](https://www.consul.io/)

  - [etcd by CoreOS](https://etcd.io/)

- [Distributed Coordination. How distributed systems reach consensus | by Imesha Sudasingha | Medium](https://loneidealist.medium.com/distributed-coordination-5eb8eabb2ff)

- [Apache Zookeeper vs etcd3. A comparison between distributed… | by Imesha Sudasingha | Medium](https://loneidealist.medium.com/apache-curator-vs-etcd3-9c1362600b26)
