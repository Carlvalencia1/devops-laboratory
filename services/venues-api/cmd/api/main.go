package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	app "github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/application/venue"
	handler "github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/infrastructure/http"
	"github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/infrastructure/postgres"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://venues:venues_dev@localhost:5432/venues_db?sslmode=disable"
		log.Println("DATABASE_URL no definida, usando valor por defecto de desarrollo")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("no se pudo crear el pool de conexiones: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("no se pudo conectar a PostgreSQL: %v", err)
	}
	log.Println("Conectado a PostgreSQL")

	repo := postgres.NewVenuePostgresRepository(pool)
	useCase := app.NewGetVenuesUseCase(repo)
	venueHandler := handler.NewVenueHandler(useCase)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /venues", venueHandler.GetVenues)

	port := ":8080"
	fmt.Printf("Servidor corriendo en http://localhost%s/venues?city=Bogotá\n", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
