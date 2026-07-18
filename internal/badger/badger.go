package badger

import (
	"fmt"
	"log"

	"github.com/dgraph-io/badger/v4"
)

func BadgerInit() *badger.DB {
	options := badger.DefaultOptions("./badger-data")
	options.Logger = nil

	db, err := badger.Open(options)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	fmt.Println(" Connected to BadgerDB successfully!")

	return db
}
