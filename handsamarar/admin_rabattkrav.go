package handsamarar

import (
	"net/http"
	"strconv"

	"kjernekraft/handsamarar/config"
	"kjernekraft/handsamarar/vising"
)

// Rabattkrav svarar på eit krav um studentrabatt.
//
// Eitt kall for båe svari: det er den same handlingi — nokon i studioet
// hev sett på beviset og sagt ja eller nei — og eit endepunkt per svar
// hadde vore tvo namn på ei avgjerd.
//
// Han svarar med *rada*, ikkje med ingen ting. Fyrr sende han 200 med
// tom kropp, og eit skript inne i malen sette klassa, ordet og dei
// slokna knappane for hand. No teiknar tenaren rada i den nye stoda si,
// og htmx byter henne inn i seg sjølv — same malen som i lista, so det
// finst berre éi form for ei krav-rad og han bur éin stad.
//
// Domenefeilen — kravet er alt avgjort av ein annan — gjeng *ogso* ut
// som ei rad, med grunnen i seg, og med 409. SvarFeilMelding hadde
// bytt ut rada med ein feilboks og late lista hoppa (ARKET §3); her
// skal grunnen standa der handlingi var. Ugilde soknader (ukjend
// krav_id, ukjent svar) gjeng den vanlege vegen: dei hev ingi rad å
// standa i.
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

	lang := GetLanguageFromRequest(r)

	krav, err := a.DB.RabattkravMedID(kravID)
	if err != nil {
		SvarFeilMelding(w, r, http.StatusNotFound, t(lang, "admin.rabatt_borte"))
		return
	}

	rad := vising.NyKravrad(*krav, lang)

	if err := a.DB.AvgjerRabattkrav(kravID, svar == "ja",
		config.GetInstance().GetCurrentTime()); err != nil {
		rad.Feil = t(lang, "admin.rabatt_borte")
		TeiknBitMedStoda(w, "pages/admin", "kravrad", http.StatusConflict, rad)
		return
	}

	rad.Svar = svar
	teiknFragment(w, "kravrad", rad)
}
