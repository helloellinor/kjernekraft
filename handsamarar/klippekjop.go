package handsamarar

import (
	"kjernekraft/handsamarar/vising"
	"net/http"
	"strconv"
)

// KlippekortVal teiknar kjøpsbolken på nytt med eit nytt val i seg.
//
// Kvar brytar i bolken er ein hx-get hit med båe ledd — slag og tal — og
// svaret er heile bolken. Valet bur difor på tenaren og ingen annan
// stad: ei sida som held valet sitt sjølv kann verta usamd med tenaren
// um kva ho syner prisen for, og då er det prisen som er gal.
func (a *App) KlippekortVal(w http.ResponseWriter, r *http.Request) {
	pakkar, err := a.DB.GetAllKlippekortPackages()
	if err != nil {
		SvarFeilMelding(w, r, http.StatusInternalServerError, "Could not load packages")
		return
	}
	tal, _ := strconv.Atoi(r.URL.Query().Get("tal"))
	val := vising.Klippevalet(pakkar, r.URL.Query().Get("slag"), tal,
		GetLanguageFromRequest(r))
	teiknFragmentFrå(w, "pages/klippekort", "klippeval", val)
}
