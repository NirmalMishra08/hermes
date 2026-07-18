package main

import (
	"fmt"
	"hermes/internal/badger"
	"hermes/internal/config"
	"hermes/internal/routes"
	"log"
	"net/http"
)

func main() {

	// ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("not able to get config, %v", err)
		return
	}

	// postgres conn

	// pgx, err := pgxpool.New(ctx, cfg.POSTGRES_CONN)
	// if err != nil {
	// 	log.Fatal("not able to connect postgres:%v\n", err)
	// 	return
	// }

	// err = pgx.Ping(ctx)
	// if err != nil {
	// 	log.Fatal("not able to connect postgres:%v\n", err)
	// 	return
	// }

	badgerDB := badger.BadgerInit()

	r := routes.New(cfg, badgerDB)

	r.SetupRoutes()

	addr := fmt.Sprintf(":%d", 8080)

	log.Printf("server starting on port :%d", 8080)

	err = http.ListenAndServe(addr, r.Handler())
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
