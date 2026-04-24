package main

import (
	"log"
	"net/http"

	"propertysnapshot/internal/config"
	"propertysnapshot/internal/web"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	server, err := web.NewServer(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("property snapshot app listening on %s", cfg.Addr())
	if err := http.ListenAndServe(cfg.Addr(), server.Handler()); err != nil {
		log.Fatal(err)
	}
}
