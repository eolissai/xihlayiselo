# xihlayiselo

A simple persistent, hash-indexed key-value store written by hand in Go.

## How it works

- **Data file** — an append-only log on disk; the source of truth.
- **Hash index** — an in-memory `map[string]int64` mapping each key to the byte offset of its record.
- On open, the log is replayed to rebuild the index; last write wins.
- Deletes write a tombstone record. `Compact` rewrites only live records to a new file.

Record format:

```
| keyLen (4B, big-endian) | valueLen (4B, big-endian) | flag (1B) | key | value |
```

`flag` is `0` for a normal record, `1` for a tombstone.

## Usage

```go
db, err := datafile.Open("db.xihlayiselo")
if err != nil {
	panic(err)
}
defer db.Close()

if err := db.Put([]byte("hello"), []byte("world")); err != nil {
	panic(err)
}

value, ok := db.Get([]byte("hello")) // "world", true

_, _ = db.Delete([]byte("hello"))

db, err = db.Compact("db.xihlayiselo") // returns the reopened file
```

Run the demo CLI:

```sh
go run ./cmd/cli
```

## Layout

```
cmd/cli/            demo program
internal/datafile/  storage engine (encoding, index, compaction)
```

See [MILESTONES.md](MILESTONES.md) for design notes and roadmap.
