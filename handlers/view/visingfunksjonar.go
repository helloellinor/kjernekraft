package view

import (
	"fmt"
	"html/template"
	"kjernekraft/handlers/web"
)

// Det visingslaget lèt malane kalla.
//
// Desse stod i getTemplateFuncs() og batt malstyraren til merkeforma, til
// slagfargane og til timeplanen. Dei stend her no, og melder seg sjølve
// inn. Malstyraren kjenner deim ikkje.
//
// Ny visingskode som malar skal nå, kjem her — ikkje i template_manager.go.
func init() {
	web.RegistrerMalfunksjonar(template.FuncMap{
		// Klassetypen som ein CSS-krok. Lista bur i slag.go.
		"classTypeClass": ClassTypeCSSClass,

		// Merket: ruta utan time er den same figuren for alle, so han
		// vert rekna ein gong og ikkje per rute.
		"markDead":       DeadSilhouette,
		"markIndex":      SkiveIndeks,
		"markSilhouette": SilhouettePath,
		"markDayTab":     DayTabPath,
		"markSliceCount": SkiveTal,
		"markGauge": func() map[string]float64 {
			x, y, r := GaugeCenter()
			return map[string]float64{"X": x, "Y": y, "R": r}
		},
		"markViewBox": func() string {
			return fmt.Sprintf("%.2f 0 %.2f %.2f", MarkLeft, MarkWidth, MarkHeight)
		},
		"markWidth":  func() float64 { return MarkWidth },
		"markHeight": func() float64 { return MarkHeight },

		// Lagringsdokka. Kontrakten er ein type, ikkje ein dict.
		"unsavedChangesBar": NewUnsavedChangesBar,

		// Rabattkrav-rada.
		"claimRow": NewClaimRow,

		// Gruppemerket i folkelista.
		"groupChip": NewGroupChip,

		// Meldingsrada.
		"messageRow": NewMessageRow,

		// Klippekjøpet som prisliste.
		"punchCardPicker": PunchCardPicker,

		// Timeplanen.
		"pastRowCount": PastRowCount,
	})
}
