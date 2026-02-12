package main

import (
	"Golang_CRUD/config"
	"Golang_CRUD/internal/container"
	"fmt"
	"log"
	"net/http"
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatal("load config error:", err)
	}

	c := container.NewContainer(cfg)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Println("Server running on", addr)
	log.Fatal(http.ListenAndServe(addr, c.Router))
}
