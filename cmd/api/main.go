package main

import (
	"log"
	"net/http"

	"shop/internal/config"
	"shop/internal/httpapi"
	"shop/internal/session"
	"shop/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := store.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := store.Migrate(db, "migrations"); err != nil {
		log.Fatal(err)
	}

	sessions, err := session.Open(cfg.RedisAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer sessions.Close()

	api := httpapi.New(db, sessions, cfg.FrontendOrigin)

	// Адрес базы в лог не пишем: в DATABASE_URL лежит пароль.
	log.Printf("слушаю %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, api.Routes()); err != nil {
		log.Fatal(err)
	}
}
