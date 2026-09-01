package handsamarar

import (
	"encoding/json"
	"kjernekraft/models"
	"net/http"
)

func (a *App) GetMembershipRules(w http.ResponseWriter, r *http.Request) {
	rules, err := a.DB.GetMembershipRules()
	if err != nil {
		SvarFeilMelding(w, r, http.StatusInternalServerError, "Could not retrieve membership rules")
		return
	}

	SvarJSON(w, rules)
}

func (a *App) SaveMembershipRules(w http.ResponseWriter, r *http.Request) {
	// TODO: Add admin authentication check here

	var rules models.MembershipRules
	if err := json.NewDecoder(r.Body).Decode(&rules); err != nil {
		SvarFeilMelding(w, r, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if err := a.DB.SaveMembershipRules(&rules); err != nil {
		SvarFeilMelding(w, r, http.StatusInternalServerError, "Could not save membership rules")
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Membership rules saved successfully",
	}

	SvarJSON(w, response)
}
