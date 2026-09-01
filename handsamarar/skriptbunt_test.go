package handsamarar

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
)

func medSkriptmappa(t *testing.T) {
	t.Helper()
	gamal := skriptMappe
	skriptMappe = "../static/js"
	t.Cleanup(func() { skriptMappe = gamal })
}

// Bunten byter ei feilkjelda mot ei onnor. Fyrr stod kvart skript i
// base.html, og gløymde du eit <script>, saag du det i malen. No stend
// rekkjefylgda i skriptFiler, og ei ny fil under static/js/ som ingen
// fører upp der, kjem *aldri* ut — utan at noko seier ifrå.
func TestBuntenHevKvarFilUnderStaticJs(t *testing.T) {
	medSkriptmappa(t)

	oppf, err := os.ReadDir(skriptMappe)
	if err != nil {
		t.Fatalf("las ikkje %s: %v", skriptMappe, err)
	}
	paaDisk := map[string]bool{}
	for _, o := range oppf {
		if !o.IsDir() && strings.HasSuffix(o.Name(), ".js") {
			paaDisk[o.Name()] = true
		}
	}

	for _, n := range skriptFiler {
		if !paaDisk[n] {
			t.Errorf("%s stend i skriptFiler, men finst ikkje under static/js/ — bunten fell", n)
		}
		delete(paaDisk, n)
	}
	for n := range paaDisk {
		t.Errorf("%s ligg under static/js/, men stend ikkje i skriptFiler — han kjem aldri ut til nokon", n)
	}
}

// htmx lyt vera fyrst: utvidingi hans og csrf.js hektar seg paa honom.
func TestBuntenSetHtmxFyrst(t *testing.T) {
	if len(skriptFiler) < 2 {
		t.Fatal("skriptFiler er for kort til aa ha ei rekkjefylgd")
	}
	if skriptFiler[0] != "htmx.min.js" {
		t.Errorf("fyrste skriptet er %q, ikkje htmx.min.js", skriptFiler[0])
	}
	htmx := slices.Index(skriptFiler, "htmx.min.js")
	for _, etter := range []string{"htmx-preload.js", "csrf.js"} {
		if i := slices.Index(skriptFiler, etter); i < 0 || i < htmx {
			t.Errorf("%s kjem ikkje etter htmx.min.js", etter)
		}
	}
}

// Endar ei fil utan semikolon og den neste byrjar med «(», bind ASI dei
// tvo saman til eit kall paa det fyrste uttrykket, og heile bunten
// sluttar aa verka — stilt.
func TestBuntenSkiljerFilone(t *testing.T) {
	medSkriptmappa(t)

	bunt, err := byggSkript()
	if err != nil {
		t.Fatalf("byggSkript: %v", err)
	}
	if n := bytes.Count(bunt, []byte("\n;\n")); n < len(skriptFiler)-1 {
		t.Errorf("fann %d skiljeteikn, venta minst %d", n, len(skriptFiler)-1)
	}

	// Og han skal faktisk innehalda det han lovar.
	for _, n := range []string{"namnemeny.js", "klippfyll.js", "sideskift.js"} {
		data, err := os.ReadFile(skriptMappe + "/" + n)
		if err != nil {
			t.Fatalf("las ikkje %s: %v", n, err)
		}
		fyrsteLina := bytes.SplitN(bytes.TrimSpace(data), []byte("\n"), 2)[0]
		if len(fyrsteLina) > 0 && !bytes.Contains(bunt, fyrsteLina) {
			t.Errorf("%s ser ikkje ut til aa vera med i bunten", n)
		}
	}
}
