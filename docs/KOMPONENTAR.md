# Komponentane — kontraktane, kort

*2. september 2026.*

ARKET seier **kvifor**. Denne fila seier **kva du lyt gjera**, og ho er
skrivi for det augneblinket du er i ferd med aa byggja noko: fyre du
skriv malen, ikkje etterpaa.

Ho finst av di grunngjevingane i ARKET §9 stend i éi tabellcelle paa
tvo tusen ord. Det er rett stad for grunnen. Det er feil stad for
sjekklista, og resultatet var at kunnskapen fanst utan aa vera
tilgjengeleg: 2. september teikna eg eit klippekort utan `.kortplass`,
og bomma paa forma, skriftstorleiken og knappeplasseringi paa ein gong —
tri feil som var **ein** feil.

**Regelen for denne fila:** legg du til ein komponent, legg du til ei
rad. Endrar nokon ein kontrakt, skal §11-sjekken endrast i same commit.

**Og fyre du finn paa eit klassenamn: sjaa etter um det finst.**
`grep -rn '\.namnet' static/css/deler/`. Same dagen tok prislappen paa
kortet namnet `.prislapp`, som er prisrada i administrasjonen — og
`clip-path`, ramma og fyllet fraa den eine rann inn i den andre. Sida
det gjekk ut yver var ei onnor sida enn den eg saag paa, so ingen ting
sa ifraa.

---

## Kortet — `.kort .klippekort-card`, `.medlemskort`, `.charge-item`

Ei vara, teikna som eit kort.

| | |
|---|---|
| **Lyt standa i** | eit element med **`.kortplass`** |
| **Form** | `aspect-ratio` frå `--kortform / --korthogd`. Heilt kort = 1, klippekort = `.5`, belastning = `1/3` |
| **Maalestokk** | `cqi` — ein prosent av **tilhaldaren**, ikkje av glaset |
| **Handlingi** | justerer **ned** (`align-items: flex-end` i `.klipprad`) |
| **Innhald** | toppen namngjev kortet, botnen ber det du kom for (`space-between`) |
| **Breidd** | `width: min(100%, var(--kortbreidd))` — **ikkje** yverstyr han |

**Fella:** `cqi` utan `container-type` fell attende paa glaset *utan at
noko seier ifraa*. Daa vert skrifti for stor, innhaldet for høgt, kortet
veks ut or forma si — og `space-between` hev ingen slakk aa leggja under
knappen. Du ser tri feil og leitar etter tri grunnar. Det er ein.

**Tilhaldaren lyt ha bestemd breidd.** `container-type: inline-size` gjer
elementet til ein maalestokk, og ein maalestokk som mæler seg etter det
han inneheld er ein ring: inne i ein flex med `align-items: start` fall
han saman til ingen ting, og kortet med honom.

> Grunnen: ARKET §9, rada for `.medlemskort` / `.klippekort-card`.

---

## Lagringsdokka — `vising.Endringsdokk`

Teljaren og dei tvo knappane som kjem fram naar noko er endra.

| | |
|---|---|
| **Bygg han med** | `{{template "endringsdokk" (endringsdokk ID Lang Skjema)}}` |
| **ID** | skjemaet peikar paa dokka med `data-dokk` |
| **Skjema** | berre naar lagreknappen stend **utanfor** skjemaet. Elles tom |
| **Ikkje** | skriv dokka for hand. Ho stod i fem malar og tri var byte for byte like |

---

## Fanone — `.faner` / `.fane`

Noko som stend i **éi av fleire stillingar**. Det er den same forma anten
det er sidefanone øvst, brytaren i timestyringi, bunkeskyvaren yver
folkelista eller vala i klippekjøpet — av di det er den same tingen.

### Storleik — den vanlegaste feilen

`.faner` er **`inline-flex`** og `.fane` er **`flex: none`**. Rekkja er
med vilje so brei som fanone i henne, og ikkje eit strå breidare.

**Ho vert likevel strekt naar ho er barn av ein flex.** `align-self` er
`stretch` som standard, og `inline-flex` vernar ikkje mot det: rekkja
fyller heile spalta og fanone flyt frå kvarandre. Det ser ut som ein
feil i komponenten. Det er det ikkje.

> **Regelen:** ligg ei `.faner` i ein flex-spalte, skal foreldret ha
> `align-items: start` — eller rekkja `align-self: start`. Rett det paa
> foreldret. Komponenten er rett.

### Kva slag fana

| | Lenkja | Knapp |
|---|---|---|
| **Naar** | valet byter **sida** | valet byter noko **inne i** sida |
| **Merke** | `aria-current="page"` | `aria-selected="true"` |
| **Adressa** | `?fane=` — tenaren les han og teiknar éin bolk | ingi adressa; ei lenkja hadde teke deg til tenaren og kome att med det du skreiv burte |
| **Rolla** | inga `role="tablist"` — det er lenkjor | `role="tablist"` + `role="tab"` + `aria-controls` |
| **Bygg** | `vising.LagFanerekkje(r, id, nykel, merkelapp, faner)` | for hand, eller som hx-get-brytarar (sjå klippeval.html) |

**Ikkje** bygg rekkja med `dict`. Structen *er* kontrakten, og eit feil
feltnamn skal vera ein byggjefeil — ein `dict` gjev deg den tome
strengen, og «Prising» sende ein gong ei rad med tri tome knappar.

### Fanone i to lag

Eit andre lag er berre ei ny `.faner` inne i bolken det fyrste laget
opna. Døme: `?fane=folk` gjev folkelista, og bunkeskyvaren yver henne er
ei `.faner rollefaner` — same komponenten, `margin-bottom: 0` av di han
sit rett yver det han siktar.

**Berre eitt lag eig adressa.** Skriv baae til `?fane=`, tek det andre
laget valet frå det fyrste. Det ytste laget er lenkjor med `?fane=`; det
indre er knappar, eller ein eigen nykel (`?slag=`, `?tal=`).

---

## Rader som svarar paa seg sjølve — `Kravrad`, `Meldingsrad`, `Gruppemerke`

Ei rad som endrar seg naar du trykkjer paa henne.

| | |
|---|---|
| **Knappen** | `hx-post` med `hx-target="closest .<rad>"` og `hx-swap="outerHTML"` |
| **Tenaren** | svarar med **rada**, teikna paa nytt i den nye stoda — same malen som i lista |
| **Feil** | stend **i** rada, ikkje i staden for henne. Lista skal ikkje hoppa (§3) |
| **Ferdig** | knappane vert *slokna*, ikkje fjerna. Tek du deim burt, fell rada saman |

---

## Svar ut or ein handsamar

| Slag | Vegen |
|---|---|
| Feil | `SvarFeilMelding(w, r, status, melding)` — **aldri** `http.Error` |
| JSON | `SvarJSON(w, v)` — **aldri** `json.NewEncoder(w)` for hand |
| Sida kjem paa nytt | `w.Header().Set("HX-Refresh", "true")` |
| Ei melding til sida | `w.Header().Set("HX-Trigger", "<hending>")` |

Unnataki er skrivne i §11-sjekken, og dei er faa: `feilsvar.go` *er*
reserven, `stilark.go`/`skriptet.go` svarar for ressursar, `fragment.go`
hev ingen soknad aa svara paa maalet til.

---

## Kva som *ikkje* skal skrivast i ein mal

Ingen `<script>`. Det som skal hende naar nokon trykkjer, skal standa paa
knappen: `hx-post`, `hx-get`, `hx-confirm`, `hx-target`.

Grunnen er ikkje smak. Nitten `fetch`-kall laag inne i malar, og adressa
laag i ein tabell eit anna stad enn knappen — difor peika «Sei upp» paa
`/api/membership/cancel`, ei rute som aldri hev funnest, og ingen saag
det.

---

## Prislappen — `.kortprislapp`

Prisen paa ei vara, forma som ein norsk prislapp.

| | |
|---|---|
| **Storleik** | fast, 140 × 48 px. `clip-path: path()` reknar i piksel, ikkje prosent |
| **Kvifor fast** | lappen er den same for 2 000 og for 10 000, so ingen ting flyttar seg naar valet skifter (§3) |
| **Forma** | kropp fraa x=16 til x=124; buken bular ut til x=0 og x=140 |
| **Buken** | tek **ikkje** heile den stutte sida: ein aattandepart flat ovanfor, ein nedanfor (6 px av 48) |
| **Papir** | `--ark-djup` — eit anna stykke papir enn kortet han heng paa |
| **Innhald** | prisen, og prisen per klipp under |

**Tvo feil eg gjorde fyrst, so ingen gjer deim att:**

1. **Tvo pseudo-sirklar attmed eit rektangel.** Det gjev fire hyrne der
   sirkel møter kant. Utlina skal vera *ei* lina.
2. **Radien lik halve høgdi.** Daa er det ein pille, ikkje ein lapp.
   Buken lyt vera mindre enn halve høgdi *og* stogga fyre hyrni — det er
   den flate aattandeparten som gjer at forma les som ein prislapp.
