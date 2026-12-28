package main

import (
	"fmt"

	"github.com/eolissai/xihlayiselo/internal/datafile"
)

func main() {
	path := "db.xihlayiselo"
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
