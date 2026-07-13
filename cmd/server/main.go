package main

import (
	"context"
	"fmt"
	"hermes/internal/config"
	"hermes/internal/routes"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("not able to get config, %v", err)
		return
	}

	// postgres conn

	pgx, err := pgxpool.New(ctx, cfg.POSTGRES_CONN)
	if err != nil {
		log.Fatal("not able to connect postgres:%v\n", err)
		return
	}

	err = pgx.Ping(ctx)
	if err != nil {
		log.Fatal("not able to connect postgres:%v\n", err)
		return
	}

	r := routes.New(cfg)

	r.SetupRoutes()

	addr := fmt.Sprintf(":%d",cfg.PORT)

	http.ListenAndServe(addr, r.Handler())
}
