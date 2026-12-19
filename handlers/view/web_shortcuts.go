package view

// Snarvegar inn i kjerna — same fila som i handlers/, same lista.
//
// Regelen huset fylgjer: *snarveg til grunnen, skriv ut sysken.* Kjerna
// er målet alle lag skriv på — `t(...)`, `veggklokka(...)` — og
// `web.T(...)` sju hundre gonger er støy, ikkje upplysning. Eit
// sysken-lag vert alltid skrive ut: `view.BuildWeekRows(...)` segjer
// kva lag du gjekk inn i.
import "kjernekraft/handlers/web"

var (
	t                  = web.T
	veggklokka         = web.WallClock
	etter              = web.IsAfter
	fyre               = web.IsBefore
	oslo               = web.Oslo
	NyMalstyrar        = web.NewTemplateManager
	GetTemplateManager = web.GetTemplateManager
)
