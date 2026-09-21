# eol_hash_indexing — Milestones

A learning-project: a simple persistent, hash-indexed key-value store written by hand in Go.

## Architecture in one paragraph

Two pieces work together:

1. **Data file** — a plain file on disk holding every record ever written, as an **append-only log**.
2. **Hash index** — an in-memory `map[string]int64` mapping each key to the **byte offset** of its record in the data file.

`Get` = one map lookup (offset) + one seek + one read.
Recovery = read the whole file back and rebuild the map; last write wins.

This is the classic **Bitcask**-style design (the same idea behind Riak's storage engine).

## Key design decisions

| Topic           | Decision                                                                                                 |
| --------------- | -------------------------------------------------------------------------------------------------------- |
| Persistence     | Append-only log file on disk; index rebuilt on open                                                      |
| Concurrency     | Single client; no locking needed for now                                                                 |
| Index structure | Go hash map (`map[string]int64`), key → record start offset                                              |
| Record format   | `keyLen (4B) + valueLen (4B) + key + value`                                                              |
| Length encoding | Fixed 4-byte `uint32`, big-endian                                                                        |
| Deletes         | Tombstone records (Milestone 3)                                                                          |
| Checksums       | Deferred (Milestone 5)                                                                                   |
| Package layout  | DB logic in `internal/`; CLI in `cmd/cli`; `pkg/` stays empty unless something genuinely needs exporting |

### Why append-only

- Sequential writes are the cheapest disk writes (no seeking, no read-modify-write).
- Crash-safe: everything before a truncated record is still valid.
- Simplifies recovery enormously — the log is the source of truth, no separate journal.

### Tradeoff worth being able to explain

A hash index is excellent for **point lookups** (`Get` one key) but poor for
**range scans**, because the file is unsorted. Databases that need ranges use
sorted structures (B-tree / Sorted String Tables) instead. We choose the hash
index deliberately.

## Remembered lessons (learning goals)

- A record must be **self-describing**: the reader needs the two lengths before
  reading key/value bytes, so it can find the next record boundary.
- The record layout is a **contract between writer and reader**; document it once,
  change it in one place.
- `valueLen = 0` is a valid record (key exists, empty value) — no special-casing.
- Do not design for the future; the format will evolve (tombstones, checksums,
  maybe varints) and that is the point.

## The record format contract

```
| keyLen (4B, big-endian uint32) | valueLen (4B, big-endian uint32) | key (keyLen bytes) | value (valueLen bytes) |
^--- map value: starting offset of this record
```

## Milestone 1 — Write & read basics

- [ ] Encode/decode a record per the format above (`encodeRecord`, `decodeRecord`)
- [ ] Append-only writer: new writes go at end of file
- [ ] In-memory index: `Put` records the starting offset; `Get` seeks there and reads back
- [ ] Public API shape: `Put`, `Get`, and an `Open`/`Close` skeleton
- [ ] Key/value type chosen (e.g. `[]byte`), used consistently

Milestone 1 is verified by writing several records and reading them back while the
process stays open (recovery is Milestone 2).

## Milestone 2 — Recovery

- [ ] On `Open`, read the whole data file from start to end, rebuild the index
- [ ] Last write to a key wins; this is the crash-safety story
- [ ] Handle a truncated final record: stop cleanly instead of erroring — that
      detection logic uses the two lengths from the format contract

## Milestone 3 — Deletes

- [ ] Add a tombstone flag to the record header (delete writes a tombstone record)
- [ ] `Delete(key)` removes the key from the index; `Get` returns `(nil, false)`
- [ ] Old data stays on disk until compaction (next milestone)

## Milestone 4 — Compaction

- [ ] Read the whole file, keep only the _latest_ version of each key,
      skip deleted keys entirely
- [ ] Write the result to a new file and swap; rebuild the index
- [ ] Expose as a manual call first (e.g. `Compact()`) – auto-trigger optional later

## Milestone 5 — Hardening (stretch)

- [ ] Checksum per record; detect corruption on read/recovery
- [ ] Varints instead of fixed 4-byte lengths (space-saving, more parsing)
- [ ] Table-driven unit tests (`internal/db`)
- [ ] Small CLI in `cmd/cli/main.go` exercising the API
- [ ] Optional: auto-compaction or size-based triggers

## Verification approach

- Unit tests on encode/decode round-trips (table-driven).
- Integration test: write to a temp dir, close, reopen, assert data read back.

## Reading order / references

- _Designing Data-Intensive Applications_, ch. 3 ("Storage and Retrieval") —
  the Bitcask and SSTable material is exactly this project.
- Go stdlib: `encoding/binary`, `os`, `io` — no external dependencies.
