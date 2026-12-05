package venue_test

import (
	"context"
	"testing"

	app "github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/application/venue"
	domain "github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/domain/venue"
)

// mockRepo es un falso repositorio para probar sin base de datos.
type mockRepo struct{}

func (m *mockRepo) FindByCity(ctx context.Context, city string) ([]domain.Venue, error) {
	return []domain.Venue{
		{ID: "1", Name: "Salón Real", City: city, Municipality: "Centro", Capacity: 100},
	}, nil
}

func TestGetVenues_Success(t *testing.T) {
	// 1. Preparamos el caso de uso con el mock
	uc := app.NewGetVenuesUseCase(&mockRepo{})

	// 2. Ejecutamos
	res, err := uc.Execute(context.Background(), "Bogota")

	// 3. Verificamos (Assertions)
	if err != nil {
		t.Fatalf("no se esperaba error, se obtuvo: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("se esperaba 1 salón, se obtuvieron %d", len(res))
	}
	if res[0].City != "Bogota" {
		t.Errorf("se esperaba ciudad Bogota, se obtuvo %s", res[0].City)
	}
}

func TestGetVenues_EmptyCity(t *testing.T) {
	uc := app.NewGetVenuesUseCase(&mockRepo{})

	// Probamos el caso de fallo (validación de negocio)
	_, err := uc.Execute(context.Background(), "")

	if err == nil {
		t.Fatal("se esperaba un error por ciudad vacía, pero no ocurrió")
	}
}
