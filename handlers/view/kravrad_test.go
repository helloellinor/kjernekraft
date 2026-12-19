package view

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"kjernekraft/database"
)

func provekrav() database.Rabattkrav {
	return database.Rabattkrav{ID: 7, Namn: "Solfrid Lie", Epost: "s@d.no",
		BedeUm: time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)}
}

func teikna(t *testing.T, rad ClaimRow) string {
	t.Helper()
	lastMaali(t)
	mal, ok := NyMalstyrar("../templates").GetTemplate("pages/admin")
	if !ok {
		t.Fatal("malen pages/admin vart ikkje lasta")
	}
	var ut bytes.Buffer
	if err := mal.ExecuteTemplate(&ut, "kravrad", rad); err != nil {
		t.Fatalf("teikning: %v", err)
	}
	return ut.String()
}

// Eit krav som ventar ber knappane sine som htmx-soknader — ikkje som
// noko eit skript lyt finna og hekta seg paa.
func TestKravradSomVentarBerHxPost(t *testing.T) {
	h := teikna(t, NewClaimRow(provekrav(), "nn"))
	for _, krav := range []string{
		`hx-post="/api/admin/rabattkrav?krav_id=7&svar=ja"`,
		`hx-post="/api/admin/rabattkrav?krav_id=7&svar=nei"`,
		`hx-target="closest .kravrad"`,
		`hx-swap="outerHTML"`,
		"Solfrid Lie",
	} {
		if !strings.Contains(h, krav) {
			t.Errorf("rada manglar %s", krav)
		}
	}
	if strings.Contains(h, "disabled") {
		t.Error("eit krav som ventar skal ha levande knappar")
	}
}

// Etter eit svar stend ordet i rada, og knappane er slokna — ikkje
// fjerna. Tek ein deim burt, hoppar rada saman under handi (ARKET §3).
func TestKravradEtterSvarErSloknaOgIkkjeBorte(t *testing.T) {
	rad := NewClaimRow(provekrav(), "nn")
	rad.Svar = "ja"
	h := teikna(t, rad)

	if strings.Count(h, "disabled") != 2 {
		t.Errorf("venta tvo slokna knappar, fann %d", strings.Count(h, "disabled"))
	}
	if strings.Contains(h, "hx-post") {
		t.Error("ei avgjord rad skal ikkje kunna sendast ein gong til")
	}
	if !strings.Contains(h, "godkjend") {
		t.Error("rada seier ikkje at ho er godkjend")
	}
	if strings.Contains(h, "admin.rabatt_godkjend") {
		t.Error("nykelen stend att — umsetjingi slo ikkje til")
	}
}

// Ein feil stend *i* rada, ikkje i staden for henne.
func TestKravradMedFeilHeldRadaOgGrunnen(t *testing.T) {
	rad := NewClaimRow(provekrav(), "nn")
	rad.Feil = "kravet er alt avgjort"
	h := teikna(t, rad)

	if !strings.Contains(h, "kravet er alt avgjort") {
		t.Error("grunnen kom ikkje med")
	}
	if !strings.Contains(h, "Solfrid Lie") {
		t.Error("rada mist innhaldet sitt — lista hadde hoppa her")
	}
	if !strings.Contains(h, "gale") {
		t.Error("rada er ikkje merkt som gale")
	}
}
