package view

import "kjernekraft/database"

// MessageRow er ei hending i meldingsfana: nokon hev sagt frå seg ei
// PT-økt, og nokon i studioet lyt sjå det.
//
// Same forma som Kravrad: tenaren teiknar rada i lista og teiknar henne
// att som svar når nokon hev teke henne. Éi form, éin stad.
type MessageRow struct {
	Melding database.Melding
	Lang    string
	// Kvittert er sett når meldingi er teki.
	Kvittert bool
	// Feil ber grunnen når det ikkje gjekk. Rada stend att med henne i
	// seg; ho kverv ikkje (ARKET §3).
	Feil string
}

// NewMessageRow byggjer ei rad som ventar.
func NewMessageRow(m database.Melding, lang string) MessageRow {
	return MessageRow{Melding: m, Lang: lang}
}

// Avgjord seier um rada er ferdig — teki eller stogga av ein feil.
func (r MessageRow) Avgjord() bool { return r.Kvittert || r.Feil != "" }
