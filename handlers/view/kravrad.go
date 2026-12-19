package view

import "kjernekraft/database"

// ClaimRow er ei rad i køen av studentrabatt-krav.
//
// Ho finst som type av di tenaren teiknar henne tvo gonger: ein gong i
// lista når sida vert lasta, og ein gong til som svar når nokon hev sagt
// ja eller nei. Same malen båe gongene — det er heile poenget med å
// senda HTML attende i staden for JSON: rada hev éi form, og ho bur
// éin stad.
type ClaimRow struct {
	Krav database.Rabattkrav
	Lang string
	// Svar er "ja", "nei" eller tomt medan kravet ventar.
	Svar string
	// Feil ber grunnen når avgjerdi ikkje gjekk igjenom. Ho stend i
	// rada og ikkje i staden for henne: lista skal ikkje hoppa under
	// handi til den som trykte (ARKET §3).
	Feil string
}

// NewClaimRow byggjer ei rad som ventar.
func NewClaimRow(k database.Rabattkrav, lang string) ClaimRow {
	return ClaimRow{Krav: k, Lang: lang}
}

// Avgjord seier um rada er ferdig — anten svara eller stogga av ein feil.
func (r ClaimRow) Avgjord() bool { return r.Svar != "" || r.Feil != "" }
