package handsamarar

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// hx-boost byter berre <main>. Det er heile grunnen til at skripti kann
// liggja der dei ligg: dei stend utanfor, og vert difor aldri køyrde um
// att. Byter nokon dette til å swappa heile <body>, vert htmx sjølv
// lasta på nytt for kvart sidebyte, og kvar lyttar kjem oppå den fyrre.
//
// Prøva vaktar tri ting: at boosten finst, at han er avgrensa til
// <main>, og at skripti vert lasta utan vilkår — eit `{{if eq
// .CurrentPage …}}` kring dei tyder at sida du *gjeng til* aldri fær
// skriptet sitt, av di me ikkje hentar ein ny <head>.
func TestBoostenByterBerreInnhaldet(t *testing.T) {
	les := func(delar ...string) string {
		b, err := os.ReadFile(filepath.Join(delar...))
		if err != nil {
			t.Fatalf("las ikkje %v: %v", delar, err)
		}
		return string(b)
	}
	base := les("templates", "layouts", "base.html")
	nav := les("templates", "components", "navigation", "navigation.html")

	// Boosten skal stå på leidingi og ingen annan stad.
	//
	// htmx *arvar* hx-target og hx-select nedyver treet. Stod dei på
	// <body>, tok dei kvart einaste hx-get på sida med seg: dei fire som
	// ikkje hev sitt eige mål — /api/charges og dei tri admin-listone —
	// slutta å byta seg sjølve og skreiv yver <main> i staden.
	// Medlemskapssida og administrasjonen vart tome, og ingen ting brast
	// synleg. Det er heile grunnen til at denne prøva finst.
	if strings.Contains(base, "<body hx-boost") || strings.Contains(base, "hx-target=\"main\"") {
		t.Error("boosten stend på <body> — då arvar kvart hx-get målet hans, " +
			"og stykke som skal byta seg sjølve skriv yver <main>")
	}
	if !strings.Contains(nav, `hx-boost="true"`) {
		t.Fatal("leidingi hev ingen hx-boost — sidebyta byggjer dokumentet um att")
	}
	for _, krav := range []string{`hx-target="main"`, `hx-select="main"`} {
		if !strings.Contains(nav, krav) {
			t.Errorf("%s manglar på leidingi", krav)
		}
	}

	// Skripti skal lastast utan vilkår: sida du *gjeng til* fær aldri ein
	// ny <head>, so eit {{if eq .CurrentPage …}} tyder at skriptet hennar
	// aldri kjem.
	i := strings.Index(base, "js/kjernekraft.js")
	j := strings.Index(base, "{{if .JS}}")
	if i < 0 || j < 0 || j < i {
		t.Fatal("fann ikkje skript-blokka")
	}
	if strings.Contains(base[i:j], "CurrentPage") {
		t.Error("skripti vert lasta etter kva sida ein stend på — " +
			"då fær sida du gjeng til aldri sitt eige skript")
	}
	if !slices.Contains(skriptFiler, "sideskift.js") {
		t.Error("sideskift.js er ikkje i bunten — leidingi og bindingane fylgjer ikkje med")
	}
}
