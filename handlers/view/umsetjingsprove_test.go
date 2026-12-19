package view

import (
	"testing"

	"kjernekraft/handlers/web"
)

// lastMaali gjer umsetjingane tilgjengelege for prøvor i denne pakka.
// Same hjelparen som i handlers/, berre med sti eit steg lenger ned.
func lastMaali(t *testing.T) map[string]map[string]interface{} {
	t.Helper()
	maali := web.LesUmsetjingarFrå("../../locales")
	for _, mål := range web.GetLocalization().GetSupportedLanguages() {
		if len(maali[mål]) == 0 {
			t.Fatalf("%s/common.json gav ingen nyklar", mål)
		}
	}
	return maali
}
