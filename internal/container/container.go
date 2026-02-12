package container

import (
	"Golang_CRUD/config"
	"Golang_CRUD/internal/handler"
	"Golang_CRUD/internal/repository"
	"Golang_CRUD/internal/server"
	"Golang_CRUD/internal/service"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

type Container struct {
	Router http.Handler
}

func NewContainer(cfg *config.Config) *Container {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("db open error:", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("db ping error:", err)
	}

	repo := repository.NewPostgresUserRepo(db)

	svc := service.NewUserService(repo)

	h := handler.NewUserHandler(svc)

	rt := server.NewRouter(h)

	return &Container{Router: rt}
}
