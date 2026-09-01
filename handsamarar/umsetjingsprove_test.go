package handsamarar

import (
	"testing"

	"kjernekraft/handsamarar/kjerne"
)

// lastMaali gjer umsetjingane tilgjengelege for prøvor i denne pakka.
//
// Han låg i localization_test.go til den fila fylgde umsetjingane inn i
// kjerne/. Prøvehjelparar kryssar ikkje pakkegrensa, so han stend her no —
// men sjølve arbeidet gjeng gjenom kjerne.LesUmsetjingarFrå, so det finst
// framleis berre éin veg inn i umsetjingane.
func lastMaali(t *testing.T) map[string]map[string]interface{} {
	t.Helper()
	maali := kjerne.LesUmsetjingarFrå("../mål")
	for _, mål := range kjerne.GetLocalization().GetSupportedLanguages() {
		if len(maali[mål]) == 0 {
			t.Fatalf("%s/common.json gav ingen nyklar", mål)
		}
	}
	return maali
}
