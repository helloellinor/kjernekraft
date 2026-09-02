package handsamarar

import (
	"net/http"
	"strconv"
)

// skjemaTalStille les eit tal or adressa utan aa svara paa noko.
//
// SkjemaTal i kjerna skriv eit feilsvar naar talet ikkje er eit tal.
// Her er eit manglande eller rart tal ikkje ein feil: bolken fell
// attende paa den vanlege pakka.
func skjemaTalStille(r *http.Request, nykel string) int {
	n, _ := strconv.Atoi(r.URL.Query().Get(nykel))
	return n
}
