package handlers

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Skripti er *ei* fil for nettlesaren og nitten filer på disken.
//
// Same grunnen som stilarket, og same maskineriet: ei lenkje, ein
// spurnad, ingi byggjesteg — Go set deim saman når dei vert bedne um.
//
// Dei låg som nitten <script defer> i base.html. Alle nitten gjekk til
// alle sidone, so det var ingi utveljing å mista, men det var nitten
// rundturar fyre sida kunde teikna ferdig. På eit nett med 40 ms
// tur-retur er det ein knapp sekund som ikkje syner i noko byte-tal.
// Sjå docs/BANDBREIDDA.md, tilrådhing 2.
//
// Rekkjefylgda stend her og ikkje i talprefiks slik som under
// static/css/deler/. Ho er semantisk og ikkje alfabetisk — htmx lyt
// koma fyre utvidingi si, og csrf.js hektar seg på htmx — og ho stod
// alt skrivi i base.html. Å døypa um nitten filer for å få henne inn i
// namni hadde flytt kunnskapen, ikkje nedskrive han.
//
// Kommentarane vert *ikkje* strokne, ulikt stilarket. Å stryka // og
// /* */ trygt or JavaScript krev at ein kjenner strengjer og
// regulæruttrykk att; utanKommentar() i stilark.go kann vera einfeld av
// di CSS ikkje hev korkje. Vinsten er liten når gzip alt tek prosaen.
var skriptMappe = "static/js"

var skriptFiler = []string{
	"htmx.min.js",
	"htmx-preload.js",
	"csrf.js",
	"feil.js",
	"rutenett.js",
	"ljosband.js",
	"klistrelag.js",
	"namnemeny.js",
	"klippfyll.js",
	"bolkveljar.js",
	"dokk.js",
	"stadfest.js",
	"folk.js",
	"endringar.js",
	"prisar.js",
	"veketal.js",
	"timeplan-veke.js",
	"dagfokus.js",
	"sideskift.js",
}

var (
	skriptLås         sync.RWMutex
	skriptBytes       []byte
	skriptAvtrykkSist string
)

// jsBundleFingerprint lagar ein streng av namn, storleik og endringstid for
// delane, so ein ser um noko hev skift utan å lesa innhaldet.
func jsBundleFingerprint() string {
	var b strings.Builder
	for _, n := range skriptFiler {
		info, err := os.Stat(filepath.Join(skriptMappe, n))
		if err != nil {
			return ""
		}
		fmt.Fprintf(&b, "%s|%d|%d\n", n, info.Size(), info.ModTime().UnixNano())
	}
	return b.String()
}

func jsBundleChanged() bool {
	nå := jsBundleFingerprint()
	skriptLås.RLock()
	same := nå == skriptAvtrykkSist && nå != ""
	skriptLås.RUnlock()
	return !same
}

// buildJSBundle les alle delane og set deim saman.
//
// Semikolonet millom filone er ikkje pynt. Endar ei fil utan eitt og
// den neste byrjar med «(», bind ASI deim saman til eit kall på det
// fyrste uttrykket — og heile bunten sluttar å verka, stilt.
func buildJSBundle() ([]byte, error) {
	var b bytes.Buffer
	for i, n := range skriptFiler {
		data, err := os.ReadFile(filepath.Join(skriptMappe, n))
		if err != nil {
			return nil, err
		}
		if i > 0 {
			b.WriteString("\n;\n")
		}
		b.Write(data)
	}
	return b.Bytes(), nil
}

// ServeJSBundle tener den samansette bunten.
//
// I utvikling vert han sett saman um att når ei fil hev skift — stat
// fyrst, les berre når noko er annleis. Endringane dine syner seg på
// neste lasting. I drift vert han sett saman éin gong.
func (a *App) ServeJSBundle(w http.ResponseWriter, r *http.Request) {
	skriptLås.RLock()
	bufra := skriptBytes
	skriptLås.RUnlock()

	if bufra != nil && IsDevelopment() && !jsBundleChanged() {
		// bunten me hev er rett
	} else if bufra == nil || IsDevelopment() {
		ny, err := buildJSBundle()
		if err != nil {
			log.Printf("skriptet: %v", err)
			http.Error(w, "Fann ikkje skriptet", http.StatusInternalServerError)
			return
		}
		avtrykk := jsBundleFingerprint()
		skriptLås.Lock()
		skriptBytes = ny
		skriptAvtrykkSist = avtrykk
		skriptLås.Unlock()
		bufra = ny
	}

	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	if IsDevelopment() {
		w.Header().Set("Cache-Control", "no-store")
	} else if r.URL.Query().Get("v") != "" {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=300")
	}
	w.Write(bufra)
}
