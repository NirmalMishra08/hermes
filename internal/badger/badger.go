package badger

import (
	"encoding/json"
	"fmt"
	"hermes/internal/model"
	"log"

	"github.com/dgraph-io/badger/v4"
)

type BadgerService interface {
	Save(document model.Document) error
	Get(id int) (model.Document, error)
	Delete(id int) error
}

type Store struct {
	db *badger.DB
}

func NewStore() (*Store, error) {
	db := BadgerInit()

	return &Store{
		db: db,
	}, nil
}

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

func (s *Store) Save(document model.Document) error {
	data, err := json.Marshal(document)
	if err != nil {
		return err
	}

	return s.db.Update(func(txn *badger.Txn) error {
		return txn.Set(
			[]byte(fmt.Sprint(document.ID)), data,
		)
	})
}

func (s *Store) Get(id int) (model.Document, error) {
	var doc model.Document

	err := s.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(fmt.Sprint(id)))
		if err != nil {
			return err
		}

		return item.Value(func(val []byte) error {
			return json.Unmarshal(val, doc)
		})
	})

	return doc, err
}

func (s *Store) Delete(id int) error {
	return s.db.Update(func(txn *badger.Txn) error {
		err := txn.Delete([]byte(fmt.Sprint(id)))
		return err
	})
}
