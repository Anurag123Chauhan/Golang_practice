package main

import (
	"log"

	"github.com/Anurag123Chauhan/goPractice/internal/db"
	"github.com/Anurag123Chauhan/goPractice/internal/env"
	"github.com/Anurag123Chauhan/goPractice/internal/store"
)

const version = "0.0.1"

func main() {

	// Load configuration from environment variables
	// If the environment variable is not set, it will use the fallback value.
	cfg := config{
		addr: env.GetString("ADDR", ":8080"),
		db: dbConfig{
			addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost/social?sslmode=disable"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE-CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		env: env.GetString("ENV", "development"),
	}
	// Checking if the database connection is valid
	db, err := db.New(cfg.db.addr, cfg.db.maxOpenConns, cfg.db.maxIdleConns, cfg.db.maxIdleTime)
	if err != nil {
		log.Panic(err)
	}
	
	// Defer closing the database so the pool remains available for the lifetime of the app
	defer db.Close()
	
	log.Println("Database connection pool established")

	app := &application{
		config: cfg,
		store:  store.NewStorage(db),
	}

	mux := app.mount()
	log.Fatal(app.run(mux))
}
