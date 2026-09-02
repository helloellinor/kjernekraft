package handsamarar

import (
	"encoding/json"
	"kjernekraft/handsamarar/config"
	"net/http"
)

// AdminSettings handles admin settings management
func (a *App) AdminSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		getSettings(w, r)
	case "POST":
		updateSettings(w, r)
	default:
		SvarFeilMelding(w, r, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// getSettings returns current settings
func getSettings(w http.ResponseWriter, r *http.Request) {
	settings := config.GetInstance()

	response := map[string]interface{}{
		"timezone": settings.GetTimezone(),
	}

	SvarJSON(w, response)
}

// updateSettings updates application settings
func updateSettings(w http.ResponseWriter, r *http.Request) {
	// Skjemafelt fyrst — det er slik htmx sender eit <select>. JSON
	// stend att for kall som alt fanst.
	tidssone := r.FormValue("timezone")
	if tidssone == "" {
		var request struct {
			Timezone string `json:"timezone"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			SvarFeilMelding(w, r, http.StatusBadRequest, "Invalid JSON")
			return
		}
		tidssone = request.Timezone
	}

	settings := config.GetInstance()

	if tidssone != "" {
		if err := settings.SetTimezone(tidssone); err != nil {
			SvarFeilMelding(w, r, http.StatusBadRequest, "Invalid timezone: "+err.Error())
			return
		}
	}

	// Klokka stend i heile huset, ikkje berre på denne fana.
	w.Header().Set("HX-Refresh", "true")
	w.WriteHeader(http.StatusOK)
}
