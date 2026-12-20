package handlers

import (
	"kjernekraft/handlers/view"
	"net/http"
	"strconv"

	"kjernekraft/models"
)

// Klippekortprisane.
//
// Same forma og same handsaminga som medlemskapsprisane: skjemaet sender
// alle pakkane, og tenaren skriv berre dei radene som faktisk er ulike.
// Sjå docs/KORREKTUREN.md.
func (a *App) AdminKlippeprisar(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		lang := GetLanguageFromRequest(r)
		pakkar, err := a.DB.GetAllKlippekortPackages()
		if err != nil {
			pakkar = nil
		}
		overstyrte, err := a.DB.Produktnamn("klippekort")
		if err != nil {
			overstyrte = nil
		}
		type rad struct {
			models.KlippekortPackage
			Namn     string
			Generert bool
		}
		rader := make([]rad, 0, len(pakkar))
		for _, p := range pakkar {
			generert := view.KlippekortNamn(lang, p)
			namn := view.Namn(overstyrte[p.ID], lang, generert)
			rader = append(rader, rad{p, namn, namn == generert})
		}
		teiknFragment(w, "admin_klippekort_prisar", map[string]interface{}{
			"Lang":      lang,
			"CSRFToken": CSRFToken(r),
			"Packages":  rader,
		})
		return
	}

	if err := r.ParseForm(); err != nil {
		SvarFeilMelding(w, r, http.StatusBadRequest, "ugyldig skjema")
		return
	}

	lang := GetLanguageFromRequest(r)

	alle, err := a.DB.GetAllKlippekortPackages()
	if err != nil {
		SvarFeilMelding(w, r, http.StatusInternalServerError, "kunne ikkje hente pakkane")
		return
	}

	for _, p := range alle {
		id := strconv.Itoa(p.ID)

		if r.FormValue("slett-"+id) != "" {
			if err := a.DB.SlettProduktnamn("klippekort", p.ID); err != nil {
				SvarFeilMelding(w, r, http.StatusInternalServerError, "kunne ikkje slette namnet")
				return
			}
			if err := a.DB.DeactivateKlippekortPackage(int64(p.ID)); err != nil {
				SvarFeilMelding(w, r, http.StatusInternalServerError, "kunne ikkje slette")
				return
			}
			continue
		}

		namn := view.ReintNamn(r.FormValue("namn-" + id))
		if namn == view.KlippekortNamn(lang, p) {
			namn = ""
		}
		if err := a.DB.SetProduktnamn("klippekort", p.ID, lang, namn); err != nil {
			SvarFeilMelding(w, r, http.StatusInternalServerError, "kunne ikkje lagre namnet")
			return
		}
		klipp := view.PrisTal(r, "klipp-"+id, p.KlippCount)
		pris := view.PrisTal(r, "pris-"+id, p.Price/100) * 100
		dagar := view.PrisTal(r, "dagar-"+id, p.ValidDays)

		if klipp == p.KlippCount && pris == p.Price && dagar == p.ValidDays {
			continue
		}

		p.KlippCount, p.Price, p.ValidDays = klipp, pris, dagar
		if err := a.DB.UpdateKlippekortPackage(p); err != nil {
			SvarFeilMelding(w, r, http.StatusInternalServerError, "kunne ikkje lagre")
			return
		}
	}

	// Nye rader.
	for suffiks, namn := range view.RowsFromForm(r) {
		nyPakke := models.KlippekortPackage{
			Name:       namn,
			Category:   r.FormValue("kategori-" + suffiks),
			KlippCount: view.PrisTal(r, "klipp-"+suffiks, 10),
			Price:      view.PrisTal(r, "pris-"+suffiks, 0) * 100,
			ValidDays:  view.PrisTal(r, "dagar-"+suffiks, 120),
			Active:     true,
		}
		nyID, err := a.DB.CreateKlippekortPackage(nyPakke)
		if err != nil {
			SvarFeilMelding(w, r, http.StatusInternalServerError, "kunne ikkje opprette")
			return
		}
		nyPakke.ID = int(nyID)
		if namn != view.KlippekortNamn(lang, nyPakke) {
			if err := a.DB.SetProduktnamn("klippekort", int(nyID), lang, namn); err != nil {
				SvarFeilMelding(w, r, http.StatusInternalServerError, "kunne ikkje lagre namnet")
				return
			}
		}
	}

	http.Redirect(w, r, URL("/admin#prisar"), http.StatusSeeOther)
}
