package venue

import "context"

// VenueRepository es el "Puerto" de salida.
// Define QUÉ necesitamos (buscar por ciudad), pero no CÓMO se hace (eso es infraestructura).
type VenueRepository interface {
	FindByCity(ctx context.Context, city string) ([]Venue, error)
}
