package handsamarar

import (
	"net/http"
	"strconv"

	"kjernekraft/handsamarar/config"
)

// Rabattkrav svarar på eit krav um studentrabatt.
//
// Eitt kall for båe svari: det er den same handlingi — nokon i studioet
// hev sett på beviset og sagt ja eller nei — og eit endepunkt per svar
// hadde vore tvo namn på ei avgjerd.
func (a *App) Rabattkrav(w http.ResponseWriter, r *http.Request) {
	// Tilgangen vert avgjord av RequireAdmin i rutaren, ikkje her.

	kravID, err := strconv.ParseInt(r.URL.Query().Get("krav_id"), 10, 64)
	if err != nil || kravID == 0 {
		SvarFeilMelding(w, r, http.StatusBadRequest, "Invalid krav_id")
		return
	}
	svar := r.URL.Query().Get("svar")
	if svar != "ja" && svar != "nei" {
		SvarFeilMelding(w, r, http.StatusBadRequest, "Invalid svar (expected ja or nei)")
		return
	}

	if err := a.DB.AvgjerRabattkrav(kravID, svar == "ja",
		config.GetInstance().GetCurrentTime()); err != nil {
		SvarFeilMelding(w, r, http.StatusConflict, t(GetLanguageFromRequest(r), "admin.rabatt_borte"))
		return
	}
	w.WriteHeader(http.StatusOK)
}
