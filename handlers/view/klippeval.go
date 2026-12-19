package view

import "kjernekraft/models"

// PunchCardChoice er kjøpsbolken som tvo brytarar og éin avlesnad.
//
// Pakkane er tvo aksar — kva slag klipp, og kor mange — og alle
// kombinasjonane er seks prisar. Å setja alle seks på sida på ein gong
// er å kasta tal på den som ser: atten tal for ei avgjerd med tvo ledd.
//
// Difor: du vel slaget, du vel talet, og *eitt* tal stend fram. Skiftar
// du val, skiftar talet — ikkje storleiken på det som stend der. Det
// som stend stille er like viktig som det som endrar seg (ARKET §3).
//
// Tenaren held valet. Kvar brytar er ein hx-get som ber båe ledd, og
// svaret er heile bolken teikna på nytt med det nye valet i seg. Ingen
// stad i nettlesaren veit kva du hev valt, so ingen stad kann vera
// usamd med tenaren.
type PunchCardChoice struct {
	Slag  []Slagval
	Tal   []Talval
	Pakke *models.KlippekortPackage
	Lang  string
	// ValdSlag og ValdTal er det som stend valt no.
	ValdSlag string
	ValdTal  int
}

// Slagval er ein av slagbrytarane.
type Slagval struct {
	Namn string
	Vald bool
}

// Talval er ein av talbrytarane.
type Talval struct {
	Tal  int
	Vald bool
}

// PunchCardPicker byggjer bolken.
//
// Står det ikkje noko val i adressa, fell han på pakka huset hev merkt
// som den vanlege — `is_popular`. Ei sida som opnar med ingen ting valt
// bed deg gjera tvo val fyre ho seier deg noko som helst.
func PunchCardPicker(pakkar []models.KlippekortPackage, slag string, tal int, lang string) PunchCardChoice {
	v := PunchCardChoice{Lang: lang}
	if len(pakkar) == 0 {
		return v
	}

	// Fyrstevalet: den populære, elles den fyrste.
	if slag == "" || tal == 0 {
		grunn := pakkar[0]
		for _, p := range pakkar {
			if p.IsPopular {
				grunn = p
				break
			}
		}
		if slag == "" {
			slag = grunn.Category
		}
		if tal == 0 {
			tal = grunn.KlippCount
		}
	}

	seddSlag := map[string]bool{}
	seddTal := map[int]bool{}
	for _, p := range pakkar {
		if !seddSlag[p.Category] {
			seddSlag[p.Category] = true
			v.Slag = append(v.Slag, Slagval{Namn: p.Category})
		}
		if !seddTal[p.KlippCount] {
			seddTal[p.KlippCount] = true
			v.Tal = append(v.Tal, Talval{Tal: p.KlippCount})
		}
	}

	// Eit slag som ikkje finst skal ikkje gjeva ei tom sida: fell attende
	// på det fyrste. Same for talet.
	if !seddSlag[slag] {
		slag = v.Slag[0].Namn
	}
	if !seddTal[tal] {
		tal = v.Tal[0].Tal
	}
	v.ValdSlag, v.ValdTal = slag, tal

	for i := range v.Slag {
		v.Slag[i].Vald = v.Slag[i].Namn == slag
	}
	for i := range v.Tal {
		v.Tal[i].Vald = v.Tal[i].Tal == tal
	}

	for i := range pakkar {
		if pakkar[i].Category == slag && pakkar[i].KlippCount == tal {
			v.Pakke = &pakkar[i]
			break
		}
	}
	return v
}

// Finst seier um kombinasjonen er noko ein kann kjøpa. Tvo slag treng
// ikkje bjoda dei same tali.
func (v PunchCardChoice) Finst() bool { return v.Pakke != nil }
