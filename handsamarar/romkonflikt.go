package handsamarar

import (
	"fmt"
	"kjernekraft/handsamarar/kjerne"
	"net/http"
	"strconv"
	"time"
)

// RoomConflict segjer um rommet alt er uppteke.
//
// Konflikten skal segjast *fyre* ein trykkjer. Ein tenar som svarar 400
// etter at du hev fylt ut alt og trykt «Legg til» hev alt kasta bort
// tidi di — og verre: han lærer deg at det er normalt aa prøva seg fram.
func (a *App) RoomConflict(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	romID, err := strconv.ParseInt(q.Get("room_id"), 10, 64)
	if err != nil {
		SvarFeilMelding(w, r, http.StatusBadRequest, "ugyldig room_id")
		return
	}

	start, err := time.ParseInLocation("2006-01-02 15:04", q.Get("date")+" "+q.Get("start"), kjerne.OsloLoc)
	if err != nil {
		SvarFeilMelding(w, r, http.StatusBadRequest, "ugyldig starttid")
		return
	}
	slutt, err := time.ParseInLocation("2006-01-02 15:04", q.Get("date")+" "+q.Get("end"), kjerne.OsloLoc)
	if err != nil {
		SvarFeilMelding(w, r, http.StatusBadRequest, "ugyldig slutttid")
		return
	}
	// Ein time som kryssar midnatt endar dagen etter.
	if !slutt.After(start) {
		slutt = slutt.AddDate(0, 0, 1)
	}

	kollisjon, err := a.DB.KrevLedigRom(romID, start, slutt)
	if err != nil {
		SvarFeilMelding(w, r, http.StatusInternalServerError, "kunde ikkje sjaa etter konflikt")
		return
	}

	svar := map[string]interface{}{"conflict": kollisjon != nil}
	if kollisjon != nil {
		lang := GetLanguageFromRequest(r)
		svar["message"] = fmt.Sprintf("%s %s–%s: %s (%s)",
			t(lang, "admin.room_busy"),
			veggklokka(kollisjon.Start).Format("15:04"),
			veggklokka(kollisjon.Slutt).Format("15:04"),
			kollisjon.Tittel, kollisjon.Lærar)
	}

	SvarJSON(w, svar)
}
