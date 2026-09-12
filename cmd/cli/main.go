package main

import (
	"fmt"

	"github.com/eolissai/eol_hash_indexing/internal/datafile"
)

func main() {
	database, err := datafile.Open("database.eol")
	if err != nil {
		panic(err)
	}
	defer database.Close()

	if err := database.Put([]byte("c3f4"), []byte("lissai")); err != nil {
		panic(err)
	}
	if err := database.Put([]byte("key"), []byte("value")); err != nil {
		panic(err)
	}

	if v, ok := database.Get([]byte("c3f4")); ok {
		fmt.Printf("c3f4 -> %s\n", v)
	}
	if _, ok := database.Get([]byte("nope")); !ok {
		fmt.Println("nope -> missing")
	}
}
