package web

import "net/http"

// PageID er namnet base.html kjenner sida på.
//
// Malen avgjer kva javascript som vert lasta med å samanlikna
// `.CurrentPage` mot faste strengar — sju vilkår i base.html:77-100. Nykelen
// stod skriven som ein lauslivd streng på baae sidor: femten handsamarar
// skreiv sin, og malen skreiv sin um att. Ein skrivefeil i den eine enden
// gav ei sida heilt utan javascript, og ingen ting sa frå — sida teikna
// seg, ho berre gjorde ingen ting.
//
// Difor ein type. Go-sida fær ein konstant kompilatoren kjenner, og
// TestMalenKjennerBerreSidenyklarSomFinst held malen si lista i takt med
// denne. Sjølve verdet gjeng ut i data-kartet som ein rein streng, av di
// det er det malen samanliknar.
type PageID string

const (
	SidaHeim          PageID = "hjem"
	SidaTimeplan      PageID = "timeplan"
	SidaMedlemskap    PageID = "medlemskap"
	SidaKlippekort    PageID = "klippekort"
	SidaBetaling      PageID = "betaling"
	SidaAdmin         PageID = "admin"
	SidaProfil        PageID = "profil"
	SidaArket         PageID = "arket"
	SidaInnsjekk      PageID = "innsjekk"
	SidaInnlogging    PageID = "innlogging"
	SidaRegistrering  PageID = "registrering"
	SidaVilkaar       PageID = "vilkaar"
	SidaGloymtPassord PageID = "gloymt-passord"
	SidaTestdata      PageID = "testdata"
)

// sidenyklar er alle nyklane som finst. Prøva samanliknar henne med det
// malen spør Etter.
var sidenyklar = []PageID{
	SidaHeim, SidaTimeplan, SidaMedlemskap, SidaKlippekort, SidaBetaling,
	SidaAdmin, SidaProfil, SidaArket, SidaInnsjekk, SidaInnlogging,
	SidaRegistrering, SidaVilkaar, SidaGloymtPassord, SidaTestdata,
}

// PageData byggjer det kvar sida treng, og legg ekstra uppå.
//
// Dei fem same nyklane — sida, målet, kjennemerket, løyvet og namnet —
// vart sette saman for hand i femten handsamarar. Det er ikkje berre
// gjentaking: `CSRFToken` som fell ut gjev eit skjema som ikkje kann
// sendast, og `IsAdmin` som fell ut gøymer administrasjonslenkja for den
// som skal hava henne. Slikt skal ein ikkje kunna gløyma.
func PageData(r *http.Request, side PageID, tittel string, ekstra map[string]any) map[string]any {
	data := map[string]any{
		"CurrentPage": string(side),
		"Title":       tittel,
		"Lang":        GetLanguageFromRequest(r),
		"CSRFToken":   CSRFToken(r),
		"IsAdmin":     SessionIsAdmin(r),
		"UserName":    SessionUserName(r),
		"ExternalCSS": []string{},
	}
	for k, v := range ekstra {
		data[k] = v
	}
	return data
}
