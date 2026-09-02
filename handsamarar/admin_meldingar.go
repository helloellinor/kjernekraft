package handsamarar

import (
	"net/http"
	"strconv"

	"kjernekraft/handsamarar/config"
	"kjernekraft/handsamarar/vising"
)

// HandsamaMelding takes a notice out of the tab.
//
// It is not deleted. An empty tab should mean "nothing is waiting" and
// not "nothing has happened" — and the day an email sender arrives, it
// is the same row it looks at: `sendt` is its column, this one is the
// humans'.
func (a *App) HandsamaMelding(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.URL.Query().Get("melding_id"), 10, 64)
	if err != nil || id == 0 {
		SvarFeilMelding(w, r, http.StatusBadRequest, "Invalid melding_id")
		return
	}

	lang := GetLanguageFromRequest(r)

	melding, err := a.DB.MeldingMedID(id)
	if err != nil {
		SvarFeilMelding(w, r, http.StatusNotFound, "Invalid melding_id")
		return
	}
	rad := vising.NyMeldingsrad(*melding, lang)

	if err := a.DB.HandsamaMelding(id, config.GetInstance().GetCurrentTime()); err != nil {
		// Grunnen stend i rada, ikkje i staden for henne (ARKET §3).
		rad.Feil = "Could not update melding"
		TeiknBitMedStoda(w, "pages/admin", "meldingsrad", http.StatusInternalServerError, rad)
		return
	}

	rad.Kvittert = true
	teiknFragment(w, "meldingsrad", rad)
}
