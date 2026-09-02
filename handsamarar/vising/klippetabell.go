package vising

import (
	"sort"

	"kjernekraft/models"
)

// Klippetabell er kjøpsbolken som ei prisliste i staden for ei trapp.
//
// Pakkane er tvo aksar: kva slag klipp, og kor mange. Det er ei matrisa,
// og ei matrisa som vert lagd fram som tri steg er den eine forma som
// gjer henne uleseleg — du vel eit slag, og so kann du aldri sjå kva det
// hine kosta. Det er nettupp den samanlikningi ein som kjøper gjer.
//
// Difor tabellen: rader er slagi, kolonnor er klipptali, og kvar celle
// er ein pris du kann trykkja på. Alt synleg, eitt trykk.
type Klippetabell struct {
	// Kolonnar er klipptali som finst, minst fyrst. Dei vert henta or
	// pakkane og ikkje skrivne inn: den dagen nokon legg til ei pakka
	// på 30 klipp, kjem kolonna av seg sjølv.
	Kolonnar []int
	Rader    []Klipperad
	// Fyll er kategorien ?fill= peikar på — du kom hit frå eit kort som
	// gjeng ut. Rada hennar vert framheva; dei hine stend att, av di
	// «fyll på» ikkje er det same som «du fær ikkje sjå resten».
	Fyll string
	Lang string
}

// Klipperad er eitt slag klipp, med ei celle per kolonne.
type Klipperad struct {
	Namn string
	Key  string
	// Celler fylgjer Kolonnar. Ei celle er nil der dette slaget ikkje
	// hev noka pakka med det talet — kategoriane treng ikkje bjoda dei
	// same tali, og gjorde dei ikkje det, hadde ein tabell som gjekk ut
	// frå at dei gjorde det synt feil pris.
	Celler   []*models.KlippekortPackage
	Framheva bool
}

// Klippetabellen byggjer tabellen or pakkane.
func Klippetabellen(pakkar []models.KlippekortPackage, fyll, lang string) Klippetabell {
	tal := map[int]bool{}
	for _, p := range pakkar {
		tal[p.KlippCount] = true
	}
	kol := make([]int, 0, len(tal))
	for t := range tal {
		kol = append(kol, t)
	}
	sort.Ints(kol)

	t := Klippetabell{Kolonnar: kol, Fyll: fyll, Lang: lang}
	for _, k := range Categories(pakkar) {
		rad := Klipperad{Namn: k.Name, Key: k.Key, Framheva: fyll != "" && fyll == k.Name}
		rad.Celler = make([]*models.KlippekortPackage, len(kol))
		for i, n := range kol {
			for j := range k.Packages {
				if k.Packages[j].KlippCount == n {
					rad.Celler[i] = &k.Packages[j]
					break
				}
			}
		}
		t.Rader = append(t.Rader, rad)
	}
	return t
}

// Tom seier um det ikkje finst noko å kjøpa.
func (t Klippetabell) Tom() bool { return len(t.Rader) == 0 || len(t.Kolonnar) == 0 }
