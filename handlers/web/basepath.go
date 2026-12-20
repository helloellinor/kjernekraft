package web

import (
	"net/http"
	"strings"
)

// Base er stigen heile appen bur under, utan skråstrek til slutt: "" når
// han stend på rota (slik han alltid hev gjort), "/kjernekraft" når han
// stend bak ein stigrutar som deler éi framdør med andre tenester.
//
// Han vert sett éin gong, i main, fyre den fyrste soknaden. Alt som
// skriv ei adressa til nettlesaren — malar, omdirigeringar, kakestigar —
// går gjennom URL, so prefikset bur éin stad.
var Base string

// SetBase les prefikset frå KJERNEKRAFT_BASE og gjer det reint:
// "kjernekraft", "/kjernekraft/" og "/kjernekraft" vert alle
// "/kjernekraft". Tomt og "/" tyder rota.
func SetBase(s string) {
	s = strings.Trim(strings.TrimSpace(s), "/")
	if s == "" {
		Base = ""
		return
	}
	Base = "/" + s
}

// URL set prefikset framfor ein stig som byrjar med "/".
//
//	URL("/elev/hjem") → "/kjernekraft/elev/hjem"
//	URL("/")          → "/kjernekraft/"
//
// Utan prefiks gjev han stigen attende urørd.
func URL(path string) string {
	return Base + path
}

// StripBase tek prefikset av soknaden fyre ruteboka ser honom, so
// rutene i server.go kann stå som dei alltid hev stade.
//
// Han tek imot båe slag: ein rutar som sender "/kjernekraft/elev/hjem"
// vidare som det er, og ein som alt hev teke prefikset av og sender
// "/elev/hjem". Kva Tailscale eller ein annan rutar gjer, treng appen
// ikkje vita.
//
// Berre "/kjernekraft" utan skråstrek vert sendt vidare til
// "/kjernekraft/": elles vert relative adressor rekna frå rota.
func StripBase(next http.Handler) http.Handler {
	if Base == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == Base {
			mål := Base + "/"
			if r.URL.RawQuery != "" {
				mål += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, mål, http.StatusMovedPermanently)
			return
		}
		if !strings.HasPrefix(r.URL.Path, Base+"/") {
			next.ServeHTTP(w, r)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = strings.TrimPrefix(r.URL.Path, Base)
		if r.URL.RawPath != "" {
			r2.URL.RawPath = strings.TrimPrefix(r.URL.RawPath, Base)
		}
		next.ServeHTTP(w, r2)
	})
}
