package view

// GroupChip er eit medlemskap i ei gruppe, slik det stend i rada til
// ein person: eit merke som er på eller av.
//
// Tenaren teiknar det båe gongene — i lista når sida kjem, og som svar
// når nokon hev trykt. Merket ber sjølv adressa som slær det andre
// vegen, so stoda finst berre éin stad: i det tenaren nett sende.
type GroupChip struct {
	GruppeID   int64
	GruppeNamn string
	BrukarID   int64
	// Paa er stoda *no*, etter at handlingi er gjord.
	Paa bool
	// Feil merkjer at endringi ikkje gjekk igjenom. Merket stend att
	// med den stoda det hadde; det kverv ikkje (ARKET §3).
	Feil bool
}

// NewGroupChip byggjer eit merke.
// brukarID er `int` av di models.User.ID er det. Merket ber honom som
// int64 innetter, so han er den same som gruppe-id-en i adressa.
func NewGroupChip(gruppeID int64, namn string, brukarID int, paa bool) GroupChip {
	return GroupChip{GruppeID: gruppeID, GruppeNamn: namn, BrukarID: int64(brukarID), Paa: paa}
}

// Neste er verdet `paa` skal ha i adressa: det motsette av stoda no.
func (m GroupChip) Neste() string {
	if m.Paa {
		return "0"
	}
	return "1"
}
