package handlers

import (
	"testing"

	"kjernekraft/handlers/web"
)

// lastMaali gjer umsetjingane tilgjengelege for prøvor i denne pakka.
//
// Han låg i localization_test.go til den fila fylgde umsetjingane inn i
// kjerne/. Prøvehjelparar kryssar ikkje pakkegrensa, so han stend her no —
// men sjølve arbeidet gjeng gjenom web.LesUmsetjingarFrå, so det finst
// framleis berre éin veg inn i umsetjingane.
func lastMaali(t *testing.T) map[string]map[string]interface{} {
	t.Helper()
	maali := web.LesUmsetjingarFrå("../locales")
	for _, mål := range web.GetLocalization().GetSupportedLanguages() {
		if len(maali[mål]) == 0 {
			t.Fatalf("%s/common.json gav ingen nyklar", mål)
		}
	}
	return maali
}
