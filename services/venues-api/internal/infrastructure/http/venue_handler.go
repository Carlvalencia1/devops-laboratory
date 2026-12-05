package http

import (
	"encoding/json"
	"net/http"

	app "github.com/Carlvalencia1/devops-laboratory/services/venues-api/internal/application/venue"
)

// VenueHandler maneja las peticiones HTTP entrantes (Adaptador de entrada)
type VenueHandler struct {
	useCase *app.GetVenuesUseCase
}

func NewVenueHandler(uc *app.GetVenuesUseCase) *VenueHandler {
	return &VenueHandler{useCase: uc}
}

// GetVenues maneja GET /venues?city=X
func (h *VenueHandler) GetVenues(w http.ResponseWriter, r *http.Request) {
	// 1. Extraer parámetros de la URL
	city := r.URL.Query().Get("city")

	// 2. Llamar al caso de uso (Dominio)
	venues, err := h.useCase.Execute(r.Context(), city)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 3. Responder en JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(venues)
}
