package view

// UnsavedChangesBar er lagringsdokka: teljaren som segjer kor mykje som er
// endra, og dei tvo knappane som gjer noko med det.
//
// Ho stod handskrivi i fem malar. Tri av deim var byte for byte like,
// og dei tvo andre skilde seg berre i ein id og eit form-attributt.
// Det er slik ein komponent utan éin heim endar: han vert kopiert, og
// so driv kopiane frå kvarandre utan at nokon vel det.
//
// Kontrakten er ein type og ikkje ein `dict`. Skriv du feil feltnamn i
// ein dict, fær du den tome strengen og ei dokk som manglar ordi sine;
// skriv du feil her, kjem det ein feil du ser. Same grunnen som
// Fanerekkje (sjå faner.go og ARKET §9).
type UnsavedChangesBar struct {
	// ID er elementet si adressa. Skjemaet peikar på henne med
	// `data-dokk`, og endringar.js finn dokka gjenom den peikaren.
	ID string
	// Lang er målet ordi skal koma på.
	Lang string
	// Skjema er `form`-attributtet på lagreknappen, og skal berre
	// setjast når knappen stend *utanfor* skjemaet han lagrar.
	// Elles er han tom, og knappen høyrer til skjemaet han stend i.
	Skjema string
}

// NewUnsavedChangesBar byggjer dokka. Han er registrert som malfunksjonen
// `endringsdokk`, so ein mal skriv:
//
//	{{template "endringsdokk" (endringsdokk "regeldokk" .Lang "")}}
func NewUnsavedChangesBar(id, lang, skjema string) UnsavedChangesBar {
	return UnsavedChangesBar{ID: id, Lang: lang, Skjema: skjema}
}
