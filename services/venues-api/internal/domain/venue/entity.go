package venue

// Venue representa un salón de eventos en el dominio.
type Venue struct {
	ID           string
	Name         string
	City         string
	Municipality string
	Capacity     int
}
