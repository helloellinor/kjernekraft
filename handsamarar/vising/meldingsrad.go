package vising

import "kjernekraft/database"

// Meldingsrad er ei hending i meldingsfana: nokon hev sagt frå seg ei
// PT-økt, og nokon i studioet lyt sjå det.
//
// Same forma som Kravrad: tenaren teiknar rada i lista og teiknar henne
// att som svar når nokon hev teke henne. Éi form, éin stad.
type Meldingsrad struct {
	Melding database.Melding
	Lang    string
	// Kvittert er sett når meldingi er teki.
	Kvittert bool
	// Feil ber grunnen når det ikkje gjekk. Rada stend att med henne i
	// seg; ho kverv ikkje (ARKET §3).
	Feil string
}

// NyMeldingsrad byggjer ei rad som ventar.
func NyMeldingsrad(m database.Melding, lang string) Meldingsrad {
	return Meldingsrad{Melding: m, Lang: lang}
}

// Avgjord seier um rada er ferdig — teki eller stogga av ein feil.
func (r Meldingsrad) Avgjord() bool { return r.Kvittert || r.Feil != "" }
