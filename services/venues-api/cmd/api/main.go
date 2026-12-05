package main

import (
	"fmt"
	"log"
	"net/http"

	app "github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/application/venue"
	handler "github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/infrastructure/http"
	"github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/infrastructure/postgres"
)

func main() {
	// 1. Inicializamos los adaptadores de infraestructura (Salida)
	repo := postgres.NewVenuePostgresRepository()

	// 2. Inicializamos los casos de uso (Aplicación)
	useCase := app.NewGetVenuesUseCase(repo)

	// 3. Inicializamos los adaptadores de entrada (HTTP)
	venueHandler := handler.NewVenueHandler(useCase)

	// 4. Configuramos las rutas
	mux := http.NewServeMux()
	mux.HandleFunc("GET /venues", venueHandler.GetVenues)

	// 5. Arrancamos el servidor
	port := ":8080"
	fmt.Printf("Servidor corriendo en http://localhost%s/venues?city=Bogota\n", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
