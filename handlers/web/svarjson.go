package web

import (
	"encoding/json"
	"log"
	"net/http"
)

// WriteJSON er den eine vegen eit JSON-svar skal ganga ut or ein handsamar.
//
// Han stod skriven for hand seks og tjuge gonger: hovudet sett, so
// kodaren laga, so Encode. Seks og tjuge høve til å gløyma hovudet — og
// gløymer du det, gjettar nettlesaren, htmx fær text/html attende og
// stikk svaret inn i sida som markup.
//
// Rekkjefylgda er ikkje valfri: hovudet lyt setjast fyre fyrste byten
// gjeng ut, og WriteHeader sender deim. Difor denne, so ingen treng
// hugsa det.
func WriteJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	skrivJSON(w, v)
}

// WriteJSONStatus er den same vegen ut for eit svar som ber ein annan
// status enn 200.
func WriteJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	skrivJSON(w, v)
}

// Feilar kodinga, er svaret alt byrja: statusen er send og noko av
// kroppen kann vera ute. Då er det for seint å svara noko anna, og det
// einaste som er att er å segja ifrå i loggen.
func skrivJSON(w http.ResponseWriter, v any) {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("json-svar: %v", err)
	}
}
