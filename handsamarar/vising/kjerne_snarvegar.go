package vising

// Snarvegar inn i kjerna — same fila som i handsamarar/, same lista.
//
// Regelen huset fylgjer: *snarveg til grunnen, skriv ut sysken.* Kjerna
// er målet alle lag skriv på — `t(...)`, `veggklokka(...)` — og
// `kjerne.T(...)` sju hundre gonger er støy, ikkje upplysning. Eit
// sysken-lag vert alltid skrive ut: `vising.BuildWeekRows(...)` segjer
// kva lag du gjekk inn i.
import "kjernekraft/handsamarar/kjerne"

var (
	t                  = kjerne.T
	veggklokka         = kjerne.Veggklokka
	etter              = kjerne.Etter
	fyre               = kjerne.Fyre
	oslo               = kjerne.Oslo
	NyMalstyrar        = kjerne.NyMalstyrar
	GetTemplateManager = kjerne.GetTemplateManager
)
