---------------------------- MODULE SchemaCache ----------------------------
(***************************************************************************)
(* Coherence of the database definition cache of PuzzleDB.                 *)
(*                                                                         *)
(* A query looks up a database definition in one transaction, through the  *)
(* cache of its node, and then writes documents in a second transaction.   *)
(* Meanwhile another node can create or drop the database. After a DDL     *)
(* commit, the node posts a message, and the other nodes erase their       *)
(* caches when they receive it.                                            *)
(*                                                                         *)
(* Algorithm = "Current"  is the code at puzzledb-go d4b3929 with the      *)
(*                        cache fixes of pull request 39.                  *)
(* Algorithm = "NoCache"  always looks up the definition in the store.     *)
(* Algorithm = "Validate" reads the definition again in the transaction    *)
(*                        which writes the documents, and starts over if   *)
(*                        it differs from the one that was looked up.      *)
(*                                                                         *)
(* Drop = "TwoTxn" removes the documents in one transaction and the        *)
(*                 definition in the next one, as the current code does.   *)
(* Drop = "OneTxn" removes both in one transaction.                        *)
(*                                                                         *)
(* Conflicts = TRUE  the store rejects a commit if a key that the          *)
(*                   transaction has read was changed since it began.      *)
(* Conflicts = FALSE overlapping transactions always commit.               *)
(***************************************************************************)
EXTENDS Integers, Sequences, TLC

CONSTANTS
    Nodes,       \* the set of nodes
    MaxDefs,     \* how many times the database can be created
    Algorithm,   \* "Current", "NoCache" or "Validate"
    Drop,        \* "TwoTxn" or "OneTxn"
    Conflicts,   \* BOOLEAN
    MaxAborts,   \* how many creations fail to commit
    MaxLost      \* how many messages are lost by a crash after the commit

ASSUME /\ Algorithm \in {"Current", "NoCache", "Validate"}
       /\ Drop \in {"TwoTxn", "OneTxn"}
       /\ Conflicts \in BOOLEAN
       /\ MaxDefs \in Nat /\ MaxAborts \in Nat /\ MaxLost \in Nat

\* No definition: the database does not exist, or it is not cached.
None == 0

(*--algorithm SchemaCache
variables
    def = None,                              \* the definition in the store
    docs = {},                               \* definitions that the stored documents were written under
    defs = 0,                                \* definitions created so far
    cache = [n \in Nodes |-> None],
    inbox = [n \in Nodes |-> 0],             \* undelivered messages
    aborts = 0,
    lost = 0,
    staleWrite = FALSE;                      \* a write was committed under an old definition

define
    Caching == Algorithm /= "NoCache"
    Others(n) == Nodes \ {n}
end define;

\* The query executor of a node.
process Writer \in {<<"writer", n>> : n \in Nodes}
variables
    used = None,        \* the definition returned by the lookup
    seen = None;        \* the definition in the store when the write transaction began
begin
Lookup:
    while TRUE do
        if Caching /\ cache[self[2]] /= None then
            used := cache[self[2]];
            goto BeginWrite;
        else
            await def /= None;
            used := def;
        end if;
Fill:   if Caching then
            cache[self[2]] := used;
        end if;
BeginWrite:
        seen := def;
Commit: if Algorithm = "Validate" /\ seen /= used then
            \* The lookup was stale. Forget it and start over.
            cache[self[2]] := None;
        elsif Algorithm = "Validate" /\ Conflicts /\ def /= seen then
            skip;       \* the store rejects the commit
        else
            docs := docs \union {used};
            staleWrite := staleWrite \/ used /= def;
        end if;
        used := None;
        seen := None;
    end while;
end process;

\* The DDL executor of a node.
process Definer \in {<<"definer", n>> : n \in Nodes}
begin
Idle:
    while TRUE do
        either
            \* CREATE DATABASE. The cache is set before the commit.
            await def = None /\ defs < MaxDefs;
            defs := defs + 1;
            if Caching then
                cache[self[2]] := defs;
            end if;
            either
                def := defs;
            or
                await aborts < MaxAborts;
                aborts := aborts + 1;
                goto Idle;
            end either;
        or
            \* DROP DATABASE.
            await def /= None;
            docs := {};
            if Drop = "OneTxn" then
                def := None;
            else
RemoveDef:      def := None;
            end if;
EraseOwn:   cache[self[2]] := None;
        end either;
Post:   either
            inbox := [n \in Nodes |-> IF n = self[2] THEN inbox[n] ELSE inbox[n] + 1];
        or
            await lost < MaxLost;
            lost := lost + 1;
        end either;
    end while;
end process;

\* The coordinator worker of a node, as the receiver of the messages.
process Receiver \in {<<"receiver", n>> : n \in Nodes}
begin
Receive:
    while TRUE do
        await inbox[self[2]] > 0;
        inbox[self[2]] := inbox[self[2]] - 1;
        cache[self[2]] := None;
    end while;
end process;
end algorithm; *)
\* BEGIN TRANSLATION
VARIABLES def, docs, defs, cache, inbox, aborts, lost, staleWrite, pc

(* define statement *)
Caching == Algorithm /= "NoCache"
Others(n) == Nodes \ {n}

VARIABLES used, seen

vars == << def, docs, defs, cache, inbox, aborts, lost, staleWrite, pc, used, 
           seen >>

ProcSet == ({<<"writer", n>> : n \in Nodes}) \cup ({<<"definer", n>> : n \in Nodes}) \cup ({<<"receiver", n>> : n \in Nodes})

Init == (* Global variables *)
        /\ def = None
        /\ docs = {}
        /\ defs = 0
        /\ cache = [n \in Nodes |-> None]
        /\ inbox = [n \in Nodes |-> 0]
        /\ aborts = 0
        /\ lost = 0
        /\ staleWrite = FALSE
        (* Process Writer *)
        /\ used = [self \in {<<"writer", n>> : n \in Nodes} |-> None]
        /\ seen = [self \in {<<"writer", n>> : n \in Nodes} |-> None]
        /\ pc = [self \in ProcSet |-> CASE self \in {<<"writer", n>> : n \in Nodes} -> "Lookup"
                                        [] self \in {<<"definer", n>> : n \in Nodes} -> "Idle"
                                        [] self \in {<<"receiver", n>> : n \in Nodes} -> "Receive"]

Lookup(self) == /\ pc[self] = "Lookup"
                /\ IF Caching /\ cache[self[2]] /= None
                      THEN /\ used' = [used EXCEPT ![self] = cache[self[2]]]
                           /\ pc' = [pc EXCEPT ![self] = "BeginWrite"]
                      ELSE /\ def /= None
                           /\ used' = [used EXCEPT ![self] = def]
                           /\ pc' = [pc EXCEPT ![self] = "Fill"]
                /\ UNCHANGED << def, docs, defs, cache, inbox, aborts, lost, 
                                staleWrite, seen >>

Fill(self) == /\ pc[self] = "Fill"
              /\ IF Caching
                    THEN /\ cache' = [cache EXCEPT ![self[2]] = used[self]]
                    ELSE /\ TRUE
                         /\ cache' = cache
              /\ pc' = [pc EXCEPT ![self] = "BeginWrite"]
              /\ UNCHANGED << def, docs, defs, inbox, aborts, lost, staleWrite, 
                              used, seen >>

BeginWrite(self) == /\ pc[self] = "BeginWrite"
                    /\ seen' = [seen EXCEPT ![self] = def]
                    /\ pc' = [pc EXCEPT ![self] = "Commit"]
                    /\ UNCHANGED << def, docs, defs, cache, inbox, aborts, 
                                    lost, staleWrite, used >>

Commit(self) == /\ pc[self] = "Commit"
                /\ IF Algorithm = "Validate" /\ seen[self] /= used[self]
                      THEN /\ cache' = [cache EXCEPT ![self[2]] = None]
                           /\ UNCHANGED << docs, staleWrite >>
                      ELSE /\ IF Algorithm = "Validate" /\ Conflicts /\ def /= seen[self]
                                 THEN /\ TRUE
                                      /\ UNCHANGED << docs, staleWrite >>
                                 ELSE /\ docs' = (docs \union {used[self]})
                                      /\ staleWrite' = (staleWrite \/ used[self] /= def)
                           /\ cache' = cache
                /\ used' = [used EXCEPT ![self] = None]
                /\ seen' = [seen EXCEPT ![self] = None]
                /\ pc' = [pc EXCEPT ![self] = "Lookup"]
                /\ UNCHANGED << def, defs, inbox, aborts, lost >>

Writer(self) == Lookup(self) \/ Fill(self) \/ BeginWrite(self)
                   \/ Commit(self)

Idle(self) == /\ pc[self] = "Idle"
              /\ \/ /\ def = None /\ defs < MaxDefs
                    /\ defs' = defs + 1
                    /\ IF Caching
                          THEN /\ cache' = [cache EXCEPT ![self[2]] = defs']
                          ELSE /\ TRUE
                               /\ cache' = cache
                    /\ \/ /\ def' = defs'
                          /\ pc' = [pc EXCEPT ![self] = "Post"]
                          /\ UNCHANGED aborts
                       \/ /\ aborts < MaxAborts
                          /\ aborts' = aborts + 1
                          /\ pc' = [pc EXCEPT ![self] = "Idle"]
                          /\ def' = def
                    /\ docs' = docs
                 \/ /\ def /= None
                    /\ docs' = {}
                    /\ IF Drop = "OneTxn"
                          THEN /\ def' = None
                               /\ pc' = [pc EXCEPT ![self] = "EraseOwn"]
                          ELSE /\ pc' = [pc EXCEPT ![self] = "RemoveDef"]
                               /\ def' = def
                    /\ UNCHANGED <<defs, cache, aborts>>
              /\ UNCHANGED << inbox, lost, staleWrite, used, seen >>

Post(self) == /\ pc[self] = "Post"
              /\ \/ /\ inbox' = [n \in Nodes |-> IF n = self[2] THEN inbox[n] ELSE inbox[n] + 1]
                    /\ lost' = lost
                 \/ /\ lost < MaxLost
                    /\ lost' = lost + 1
                    /\ inbox' = inbox
              /\ pc' = [pc EXCEPT ![self] = "Idle"]
              /\ UNCHANGED << def, docs, defs, cache, aborts, staleWrite, used, 
                              seen >>

RemoveDef(self) == /\ pc[self] = "RemoveDef"
                   /\ def' = None
                   /\ pc' = [pc EXCEPT ![self] = "EraseOwn"]
                   /\ UNCHANGED << docs, defs, cache, inbox, aborts, lost, 
                                   staleWrite, used, seen >>

EraseOwn(self) == /\ pc[self] = "EraseOwn"
                  /\ cache' = [cache EXCEPT ![self[2]] = None]
                  /\ pc' = [pc EXCEPT ![self] = "Post"]
                  /\ UNCHANGED << def, docs, defs, inbox, aborts, lost, 
                                  staleWrite, used, seen >>

Definer(self) == Idle(self) \/ Post(self) \/ RemoveDef(self)
                    \/ EraseOwn(self)

Receive(self) == /\ pc[self] = "Receive"
                 /\ inbox[self[2]] > 0
                 /\ inbox' = [inbox EXCEPT ![self[2]] = inbox[self[2]] - 1]
                 /\ cache' = [cache EXCEPT ![self[2]] = None]
                 /\ pc' = [pc EXCEPT ![self] = "Receive"]
                 /\ UNCHANGED << def, docs, defs, aborts, lost, staleWrite, 
                                 used, seen >>

Receiver(self) == Receive(self)

Next == (\E self \in {<<"writer", n>> : n \in Nodes}: Writer(self))
           \/ (\E self \in {<<"definer", n>> : n \in Nodes}: Definer(self))
           \/ (\E self \in {<<"receiver", n>> : n \in Nodes}: Receiver(self))

Spec == Init /\ [][Next]_vars

\* END TRANSLATION

(***************************************************************************)
(* No documents are committed under a definition that is not the current   *)
(* one at the time of the commit.                                          *)
(***************************************************************************)
NoStaleWrite == ~staleWrite

(***************************************************************************)
(* All stored documents belong to the current definition. Otherwise they   *)
(* are left behind by a drop, and reappear when the database is created    *)
(* again.                                                                  *)
(***************************************************************************)
NoOrphan == \A d \in docs : d = def

(***************************************************************************)
(* When all messages are delivered and nothing is running, no cache holds  *)
(* an old definition.                                                      *)
(***************************************************************************)
Quiet == /\ \A n \in Nodes : inbox[n] = 0
         /\ \A n \in Nodes : /\ pc[<<"writer", n>>] = "Lookup"
                             /\ pc[<<"definer", n>>] = "Idle"
CacheSettles == Quiet => \A n \in Nodes : cache[n] \in {None, def}

Symmetry == Permutations(Nodes)
=============================================================================
