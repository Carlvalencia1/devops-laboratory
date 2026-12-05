package postgres

import (
	"context"

	domain "github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/domain/venue"
)

// VenuePostgresRepository implementa la interfaz domain.VenueRepository
type VenuePostgresRepository struct {
	// Aquí iría la conexión a la BD (ej. *sql.DB)
}

func NewVenuePostgresRepository() *VenuePostgresRepository {
	return &VenuePostgresRepository{}
}

func (r *VenuePostgresRepository) FindByCity(ctx context.Context, city string) ([]domain.Venue, error) {
	// TODO: Implementar la consulta SQL real
	// Por ahora retornamos datos quemados para que el flujo funcione
	return []domain.Venue{
		{ID: "1", Name: "Hacienda San José", City: city, Municipality: "La Calera", Capacity: 200},
		{ID: "2", Name: "Salón Ébano", City: city, Municipality: "Usaquén", Capacity: 150},
	}, nil
}
