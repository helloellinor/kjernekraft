package view

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Dokka teiknar seg, og ho ber baae knappane og teljaren.
//
// Ho stod handskrivi i fem malar fyrr. Slær partialen feil, skal det
// ryka her og ikkje på ei admin-sida ingen prøve opnar.
func TestDokkaTeiknarSegHeil(t *testing.T) {
	lastMaali(t)
	tm := NyMalstyrar("../templates")
	mal, ok := tm.GetTemplate("pages/min-profil")
	if !ok {
		t.Fatal("malen pages/min-profil vart ikkje lasta")
	}

	var ut bytes.Buffer
	if err := mal.ExecuteTemplate(&ut, "endringsdokk", NewUnsavedChangesBar("prove-dokk", "nn", "profil")); err != nil {
		t.Fatalf("teikning: %v", err)
	}
	h := ut.String()

	for _, krav := range []string{
		`id="prove-dokk"`,     // adressa endringar.js finn henne på
		`form="profil"`,       // knappen stend utanfor skjemaet
		`class="endringstal"`, // teljaren endringar.js les
		`data-angra`,          // angreknappen han hektar seg på
		`type="submit"`,
		// Aatvaringi htmx-vakti les naar ei boosta lenkje vil byta bolken.
		`data-aatvaring="Du hev`,
	} {
		if !strings.Contains(h, krav) {
			t.Errorf("dokka manglar %s", krav)
		}
	}
	if strings.Contains(h, "profile.save") {
		t.Error("ordi kom ikkje gjenom umsetjingi — nykelen stend att i utskrifti")
	}
}

// Utan skjema skal det ikkje standa noko form-attributt. Eit tomt
// `form=""` peikar på ingen ting, og knappen sluttar å lagra.
func TestDokkaUtanSkjemaHevIkkjeFormAttributt(t *testing.T) {
	lastMaali(t)
	tm := NyMalstyrar("../templates")
	mal, _ := tm.GetTemplate("pages/min-profil")
	var ut bytes.Buffer
	if err := mal.ExecuteTemplate(&ut, "endringsdokk", NewUnsavedChangesBar("d", "nn", "")); err != nil {
		t.Fatalf("teikning: %v", err)
	}
	if strings.Contains(ut.String(), "form=") {
		t.Error(`tomt Skjema gav likevel eit form-attributt`)
	}
}

// Og kvar mal som hadde ei dokk, skal framleis be um henne.
func TestMalaneSomHaddeDokkBerUmHenne(t *testing.T) {
	for _, f := range []string{
		"modules/admin/admin-membership-rules.html",
		"modules/admin/admin-klippekort-prisar.html",
		"modules/admin/admin-medlemskapsprisar.html",
		"modules/admin/admin-class-management.html",
		"pages/min-profil.html",
	} {
		b, err := os.ReadFile(filepath.Join("../templates", f))
		if err != nil {
			t.Fatalf("las ikkje %s: %v", f, err)
		}
		if !bytes.Contains(b, []byte(`{{template "endringsdokk"`)) {
			t.Errorf("%s hev mist dokka si", f)
		}
	}
}
