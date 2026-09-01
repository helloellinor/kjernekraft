package vising

import (
	"testing"

	"kjernekraft/handsamarar/kjerne"
)

// lastMaali gjer umsetjingane tilgjengelege for prøvor i denne pakka.
// Same hjelparen som i handsamarar/, berre med sti eit steg lenger ned.
func lastMaali(t *testing.T) map[string]map[string]interface{} {
	t.Helper()
	maali := kjerne.LesUmsetjingarFrå("../../mål")
	for _, mål := range kjerne.GetLocalization().GetSupportedLanguages() {
		if len(maali[mål]) == 0 {
			t.Fatalf("%s/common.json gav ingen nyklar", mål)
		}
	}
	return maali
}
