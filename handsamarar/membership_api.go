package handsamarar

import (
	"net/http"
)

// FreezeMembership handles membership freeze requests
func (a *App) FreezeMembership(w http.ResponseWriter, r *http.Request) {
	user := brukaren(r)

	userID := int64(user.ID)
	err := a.DB.UpdateMembershipStatus(userID, "freeze_requested")
	if err != nil {
		SvarFeilMelding(w, r, http.StatusInternalServerError, "Could not freeze membership")
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Forespørsel om frysing er sendt!",
	}

	// Sida kjem på nytt. Ei endring på medlemskapet syner seg i kortet,
	// i knappane og i klippekort-bolken — alle teikna av tenaren. Det
	// er htmx sitt ord for det location.reload() gjorde.
	w.Header().Set("HX-Refresh", "true")
	SvarJSON(w, response)
}

// CancelFreezeRequest handles cancellation of freeze requests
func (a *App) CancelFreezeRequest(w http.ResponseWriter, r *http.Request) {
	user := brukaren(r)

	userID := int64(user.ID)
	err := a.DB.UpdateMembershipStatus(userID, "active")
	if err != nil {
		SvarFeilMelding(w, r, http.StatusInternalServerError, "Could not cancel freeze request")
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Forespørsel om frysing er trukket tilbake!",
	}

	// Sida kjem på nytt. Ei endring på medlemskapet syner seg i kortet,
	// i knappane og i klippekort-bolken — alle teikna av tenaren. Det
	// er htmx sitt ord for det location.reload() gjorde.
	w.Header().Set("HX-Refresh", "true")
	SvarJSON(w, response)
}

// UnfreezeMembership handles membership unfreeze requests
func (a *App) UnfreezeMembership(w http.ResponseWriter, r *http.Request) {
	user := brukaren(r)

	// UnfreezeMembership og ikkje UpdateMembershipStatus: det er han som
	// skuver utlaupet fram med den tidi medlemskapet stod frose. Sjå
	// database/database.go.
	userID := int64(user.ID)
	err := a.DB.UnfreezeMembership(userID)
	if err != nil {
		SvarFeilMelding(w, r, http.StatusInternalServerError, "Could not unfreeze membership")
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Medlemskapet er reaktivert!",
	}

	// Sida kjem på nytt. Ei endring på medlemskapet syner seg i kortet,
	// i knappane og i klippekort-bolken — alle teikna av tenaren. Det
	// er htmx sitt ord for det location.reload() gjorde.
	w.Header().Set("HX-Refresh", "true")
	SvarJSON(w, response)
}
