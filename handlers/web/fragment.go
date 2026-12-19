package web

import (
	"log"
	"net/http"
)

// RenderPartial renders one named template from the admin page's set.
func RenderPartial(w http.ResponseWriter, namn string, data any) {
	RenderPartialFrom(w, "pages/admin", namn, data)
}

// RenderPartialWithStatus er den same, men med ei stoda sett fyrst.
//
// Rekkjefylgda er ikkje valfri: hovudet lyt setjast fyre WriteHeader,
// og WriteHeader fyre kroppen. Han finst av di eit htmx-svar kann bera
// baade ei feilstoda *og* det nye innhaldet i målet — sjå
// admin_rabattkrav.go.
func RenderPartialWithStatus(w http.ResponseWriter, side, namn string, stoda int, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(stoda)
	tm := GetTemplateManager()
	mal, ok := tm.GetTemplate(side)
	if !ok {
		tm.ReloadTemplates()
		mal, ok = tm.GetTemplate(side)
	}
	if !ok {
		log.Printf("malen %s finst ikkje", side)
		return
	}
	if err := mal.ExecuteTemplate(w, namn, data); err != nil {
		log.Printf("feil ved teikning av %s or %s: %v", namn, side, err)
	}
}

// TeiknFragmentFrå renders one named template from a page's template set.
//
// It must be the page's set, not the fragment's own file: only the page
// carries the layouts, components and modules a fragment may reference.
// Render outside it and the failure is silent — htmx swaps nothing in
// when the response is an error.
func RenderPartialFrom(w http.ResponseWriter, side, namn string, data any) {
	tm := GetTemplateManager()
	mal, ok := tm.GetTemplate(side)
	if !ok {
		tm.ReloadTemplates()
		mal, ok = tm.GetTemplate(side)
	}
	if !ok {
		http.Error(w, "malen finst ikkje", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := mal.ExecuteTemplate(w, namn, data); err != nil {
		log.Printf("feil ved teikning av %s or %s: %v", namn, side, err)
		http.Error(w, "feil ved teikning", http.StatusInternalServerError)
	}
}
