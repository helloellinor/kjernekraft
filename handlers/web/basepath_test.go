package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStigprefiks(t *testing.T) {
	defer SetBase("")

	t.Run("SetBase reinskar prefikset", func(t *testing.T) {
		for inn, ut := range map[string]string{
			"":              "",
			"/":             "",
			"kjernekraft":   "/kjernekraft",
			"/kjernekraft":  "/kjernekraft",
			"/kjernekraft/": "/kjernekraft",
			" /a/b/ ":       "/a/b",
		} {
			SetBase(inn)
			if Base != ut {
				t.Errorf("SetBase(%q) gav %q, venta %q",
					inn, Base, ut)
			}
		}
	})

	t.Run("URL er urørd utan prefiks", func(t *testing.T) {
		SetBase("")
		if g := URL("/elev/hjem"); g != "/elev/hjem" {
			t.Errorf("fekk %q", g)
		}
	})

	t.Run("URL set prefikset framfor", func(t *testing.T) {
		SetBase("/kjernekraft")
		if g := URL("/elev/hjem"); g != "/kjernekraft/elev/hjem" {
			t.Errorf("fekk %q", g)
		}
		if g := URL("/"); g != "/kjernekraft/" {
			t.Errorf("fekk %q", g)
		}
	})

	t.Run("StripBase tek imot båe slag rutarar", func(t *testing.T) {
		SetBase("/kjernekraft")
		var sett string
		h := StripBase(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				sett = r.URL.Path
			}))
		for inn, ut := range map[string]string{
			"/kjernekraft/elev/hjem": "/elev/hjem",
			"/kjernekraft/":          "/",
			"/elev/hjem":             "/elev/hjem",
			"/kjernekraftx/elev":     "/kjernekraftx/elev",
		} {
			sett = ""
			req := httptest.NewRequest("GET", inn, nil)
			h.ServeHTTP(httptest.NewRecorder(), req)
			if sett != ut {
				t.Errorf("%s kom fram som %q, venta %q",
					inn, sett, ut)
			}
		}
	})

	t.Run("prefikset utan skråstrek vert sendt vidare", func(t *testing.T) {
		SetBase("/kjernekraft")
		h := StripBase(http.NotFoundHandler())
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/kjernekraft?lang=en", nil)
		h.ServeHTTP(w, req)
		mål := w.Header().Get("Location")
		if w.Code != http.StatusMovedPermanently ||
			mål != "/kjernekraft/?lang=en" {
			t.Errorf("fekk %d til %q", w.Code, mål)
		}
	})
}
