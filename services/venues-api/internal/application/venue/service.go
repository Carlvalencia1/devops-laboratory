package venue

import (
	"context"
	"errors"

	domain "github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/domain/venue"
)

// GetVenuesUseCase es el caso de uso para buscar salones.
type GetVenuesUseCase struct {
	repo domain.VenueRepository
}

// NewGetVenuesUseCase inyecta la dependencia (el repositorio).
func NewGetVenuesUseCase(repo domain.VenueRepository) *GetVenuesUseCase {
	return &GetVenuesUseCase{repo: repo}
}

// Execute ejecuta la lógica de negocio.
func (uc *GetVenuesUseCase) Execute(ctx context.Context, city string) ([]domain.Venue, error) {
	// Regla de negocio: La ciudad es obligatoria
	if city == "" {
		return nil, errors.New("la ciudad es obligatoria para la búsqueda")
	}

	// Delegamos la búsqueda al puerto (repositorio)
	return uc.repo.FindByCity(ctx, city)
}
