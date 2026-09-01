package handsamarar

import (
	"net/http"
	"net/http/httptest"

	"kjernekraft/handsamarar/vising"
)

// proveFanerekkje byggjer ei fanerekkje for ei prøva.
//
// Han låg i faner_test.go til den fila fylgde fanone inn i vising/.
// Prøvehjelparar kryssar ikkje pakkegrensa, so han stend her og.
//
// Han gjeng gjenom vising.LagFanerekkje() og ikkje utanum — same grunnen
// som i originalen: ei prøva som byggjer structen for hand prøver ikkje
// det sida gjer.
func proveFanerekkje(id, vald string, nyklar ...string) vising.Fanerekkje {
	faner := make([]vising.Tab, len(nyklar))
	for i, k := range nyklar {
		faner[i] = vising.Tab{Key: k, Name: k}
	}
	r := httptest.NewRequest(http.MethodGet, "/?fane="+vald, nil)
	return vising.LagFanerekkje(r, id, "fane", id, faner)
}
