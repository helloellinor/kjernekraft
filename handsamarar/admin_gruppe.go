package handsamarar

import (
	"net/http"
	"strconv"
	"strings"

	"kjernekraft/handsamarar/vising"
)

// Gruppone i administrasjonen.
//
// Ei gruppe er kven du høyrer til, ikkje kva du fær gjera. Difor stend
// ho ikkje i det same skjemaet som lærar- og administratorknappane: den
// dagen dei tvo ser like ut, er «gjev tilgang til reformer» og «gjer til
// administrator» den same handlingi for auga som gjer henne.

// LagGruppe lagar ei gruppe.
func (a *App) LagGruppe(w http.ResponseWriter, r *http.Request) {
	// Tilgangen vert avgjord av RequireAdmin i rutaren, ikkje her.

	// FormValue tek båe: htmx sender feltet i kroppen med hx-include,
	// og eldre kall la det i adressa.
	namn := strings.TrimSpace(r.FormValue("namn"))
	if namn == "" {
		SvarFeilMelding(w, r, http.StatusBadRequest, "namn is required")
		return
	}
	if _, err := a.DB.LagGruppe(namn); err != nil {
		SvarFeilMelding(w, r, http.StatusInternalServerError, "Could not create group")
		return
	}
	// Sida kjem på nytt. Gruppa skal standa i kvar person si rad *og* i
	// veljaren på timeplanfana, og båe er teikna av tenaren — eit stykke
	// hadde nått den eine og ikkje den andre.
	w.Header().Set("HX-Refresh", "true")
	w.WriteHeader(http.StatusOK)
}

// SlettGruppe tek gruppa burt og opnar timane hennar att.
func (a *App) SlettGruppe(w http.ResponseWriter, r *http.Request) {
	// Tilgangen vert avgjord av RequireAdmin i rutaren, ikkje her.

	id, err := strconv.ParseInt(r.URL.Query().Get("gruppe"), 10, 64)
	if err != nil || id == 0 {
		SvarFeilMelding(w, r, http.StatusBadRequest, "Invalid gruppe")
		return
	}
	if err := a.DB.SlettGruppe(id); err != nil {
		SvarFeilMelding(w, r, http.StatusInternalServerError, "Could not delete group")
		return
	}
	// Same grunnen som i LagGruppe: timane gruppa heldt vert opne att,
	// og det syner seg fleire stader enn i denne rada.
	w.Header().Set("HX-Refresh", "true")
	w.WriteHeader(http.StatusOK)
}

// Gruppemedlem slær medlemskapet av eller på.
func (a *App) Gruppemedlem(w http.ResponseWriter, r *http.Request) {
	// Tilgangen vert avgjord av RequireAdmin i rutaren, ikkje her.

	gruppe, err := strconv.ParseInt(r.URL.Query().Get("gruppe"), 10, 64)
	if err != nil || gruppe == 0 {
		SvarFeilMelding(w, r, http.StatusBadRequest, "Invalid gruppe")
		return
	}
	brukar, err := strconv.ParseInt(r.URL.Query().Get("brukar"), 10, 64)
	if err != nil || brukar == 0 {
		SvarFeilMelding(w, r, http.StatusBadRequest, "Invalid brukar")
		return
	}
	paa := r.URL.Query().Get("paa") == "1"

	// Namnet kjem or basen, ikkje or adressa. Eit namn klienten sender
	// er eit namn klienten kann finna på, og det skulde stade i sida.
	g, err := a.DB.GruppeMedID(gruppe)
	if err != nil {
		SvarFeilMelding(w, r, http.StatusNotFound, "Ukjend gruppe")
		return
	}
	namn := g.Namn

	if err := a.DB.SettGruppemedlem(gruppe, brukar, paa); err != nil {
		// Merket kjem attende med stoda det *hadde* — endringi gjekk
		// ikkje igjenom — og med `gale` på seg. Det kverv ikkje, av di
		// rada ikkje skal hoppa under handi (ARKET §3).
		merke := vising.NyGruppemerke(gruppe, namn, int(brukar), !paa)
		merke.Feil = true
		TeiknBitMedStoda(w, "pages/admin", "gruppemerke", http.StatusInternalServerError, merke)
		return
	}
	teiknFragment(w, "gruppemerke", vising.NyGruppemerke(gruppe, namn, int(brukar), paa))
}
