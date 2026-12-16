package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	domain "github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/domain/venue"
)

// VenuePostgresRepository implementa domain.VenueRepository usando PostgreSQL.
type VenuePostgresRepository struct {
	pool *pgxpool.Pool
}

// NewVenuePostgresRepository recibe el pool ya inicializado.
func NewVenuePostgresRepository(pool *pgxpool.Pool) *VenuePostgresRepository {
	return &VenuePostgresRepository{pool: pool}
}

// FindByCity consulta todos los salones de una ciudad.
func (r *VenuePostgresRepository) FindByCity(ctx context.Context, city string) ([]domain.Venue, error) {
	const query = `
		SELECT id, name, city, municipality, capacity
		FROM venues
		WHERE city = $1
		ORDER BY name
	`

	rows, err := r.pool.Query(ctx, query, city)
	if err != nil {
		return nil, fmt.Errorf("error consultando venues por ciudad: %w", err)
	}
	defer rows.Close()

	var venues []domain.Venue
	for rows.Next() {
		var v domain.Venue
		if err := rows.Scan(&v.ID, &v.Name, &v.City, &v.Municipality, &v.Capacity); err != nil {
			return nil, fmt.Errorf("error escaneando venue: %w", err)
		}
		venues = append(venues, v)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterando filas: %w", err)
	}

	return venues, nil
}
