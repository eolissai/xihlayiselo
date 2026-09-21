package main

import (
	"fmt"

	"github.com/eolissai/eol_hash_indexing/internal/datafile"
)

func main() {
	path := "db.eol"
	baseDatabase, err := datafile.Open(path)
	if err != nil {
		panic(err)
	}

	database, err := baseDatabase.Compact(path)
	baseDatabase.Close()
	defer database.Close()

	if v, ok := database.Get([]byte("c3f4")); ok {
		fmt.Printf("c3f4 -> %s\n", v)
	}
	if _, ok := database.Get([]byte("nope")); !ok {
		fmt.Println("nope -> missing")
	}
}
