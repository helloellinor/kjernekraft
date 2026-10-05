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
| **Storleik** | 6,5 × 3 rem (104 : 48). 104 × 48 px under 48em, 134 × 62 yver, av di huset skalerer rotskrifti med `--maalestokk` |
| **Forma fylgjer boksen** | `mask` med `--lapp-form` (SVG med `viewBox`), ikkje `clip-path: path()`. Sjå feil 3 |
| **Kvifor fast breidd** | lappen er den same for 2 000 og for 10 000, so ingen ting flyttar seg når valet skifter (§3) |
| **Forma** | kropp frå x=7,7 til x=96,3; buken bular ut til x=0 og x=104 |
| **Buken** | grunn: 7,7 px av 48 i hogd, knapt ein sjettepart — same tilhøvet som på forbiletet (26 av 161). Sidehøvet er ikkje forbiletet sitt: det er 291 : 161, boksen 104 : 48 |
| **Bogen** | tvo speglvende `C`-ar med kontrollpunkti loddrett i båe endane. Ikkje `A` — sjå feil 4 |
| **Papir** | `--lapp-papir` — varm krem, etikettrullen. Ikkje huset sitt ark og ingen produktfarge: krem tyder papir og ikkje anna |
| **Blekk** | `--lapp-blekk` og `--lapp-blekk-lys` — lappen sitt eige. Prispistolen slær mest svart same kva rom lappen stend i |
| **Klistra på** | `rotate(-1.5deg)` på lappen, `--skugge-lapp` på `.lappefeste` utanpå |
| **Innhald** | prisen, og prisen per klipp under. Breidast i huset: «500/klipp» på 52 px, i ein kropp på 89 |

### `.lappefeste` — den som kastar skuggen

Lappen ligg inni eit `<span class="lappefeste">` som ikkje gjer anna enn
å bera `filter: var(--skugge-lapp)`.

**Det må vera slik.** CSS legg `filter` fyre klipp og maske, so eit
`drop-shadow` på lappen sjølv vert skore burt saman med hyrna. Målingi og
grunngjevingi stend i ARKET §2.

Vridingi stend på lappen og skuggen utanpå, i den rekkjefylgja: då
vert skuggen rekna etter vridingi, og ljoset kjem endå rett ovanfrå
(§2 — éi sol).

**Fire feil eg gjorde fyrst, so ingen gjer deim att:**

1. **Tvo pseudo-sirklar attmed eit rektangel.** Det gjev fire hyrne der
   sirkel møter kant. Utlina skal vera *ei* lina.
2. **Radien lik halve høgdi.** Daa er det ein pille, ikkje ein lapp.
3. **Ein veg i piksel på ein boks i rem.** `clip-path: path()` reknar i
   absolutte piksel, boksen stod i `rem`, og på ein brei skjerm vart teksti
   skori av. Retta med ei SVG-maske med `viewBox`. Heile soga stend i
   ARKET §2. **Prøv alltid ein brei skjerm òg.**
4. **Buken gjeten i staden for målt.** Fyrst 24 px av 48 — helvti av
   høgdi — og det var ei snelle. Og bogen var ein sirkelboge, som er ei
   onnor form: i kvartshøgdi stend utlina 54 % ute på eit ekte
   forbilete, 50 % med `C`-ane våre og 23 % med ein sirkel. Ein
   prislapp er flat ved hyrna, bratt på midten og flat i det ytste
   punktet — ein S. Mål han på eit bilete av ein lapp fyrr du
   endrar tali.

---

## Hjelpetekst — `.merknad.opplysing`, ikkje `.page-description`

Ein tekst som seier kva noko *gjer*, rett yver det, er hjelp og ikkje
brødtekst. Huset hev nesten ingi brødtekst: kvar tekst hev ei rolle, og
rolla er klassa.

| Klasse | Rolle |
|---|---|
| `.page-description` | leidingi **under sidetittelen**. 62ch, luft ned til det fyrste du kan gjera |
| `.merknad` | står fyre eit trykk du ikkje kann gjera um att. Raud strek i margen |
| `.merknad.opplysing` | det same, men det er berre sant og ikkje fårlegt: strek i husfargen. **Dette er hjelpeteksti** |

Tvo stader hev teke same valet no: hjelpi til vekefeltet i timeseriane
(sjå 74-timeseriar.css, som skreiv av seg ein `.serievink` for dette),
og leidingi yver klippekjøpet. Den siste stod som `.page-description`
under ei `h2` — leidingi til sida, lånt til ein bolk — og då las ho som
brødtekst av di ho *var* brødtekst med ein annan farge.

### Kvar merknad lyt segja kven han høyrer til — `.notat`

Ein merknad er festa til éin ting, og romet er det einaste som segjer kven.
Difor stend han aldri åleine: han og emnet hans stend i ein `.notat`.

```html
<div class="notat">
  <p class="merknad">Ingi betaling skjer no.</p>
  <button class="btn">Kjøp</button>
</div>
```

`.notat` er ei fleksispalte med `gap: var(--rom-2)` og ingen margin
(`10-kortet.css`). Ho ber ingi måling, ingen farge og ingi ramma — ho er ei
gruppering og ingen ting anna. Foreldret sitt gap fell utanfor paret, so romet
utanfor er alltid større enn romet inni, og det er heile §6.

**Retningi er ikkje ei klassa.** Ho er kva du pakkar inn saman med merknaden:

| Kva du pakkar inn | Kva det tyder | Døme |
|---|---|---|
| merknaden **fyrst**, so emnet | han gjeld det under: knappen, feltet, lista | kjøpsknappen (`klippeval.html`), avlysingi (`admin-class-management.html`) |
| emnet **fyrst**, so merknaden | han gjeld det yver | kortlista (`payment-methods-container.html`), vekefeltet, medlemskortet |

Tvo merknader um det same er **éin** ting: dei stend i den same `.notat`-en og
difor `--rom-2` frå kvarandre.

Merknaden ber **ingen** margin, korkje innpakka eller ikkje. Éin stad stend han
utan `.notat` — `.utanseriehint`, der emnet er heile steget under og merknaden
stend i ei mal-grein som sluttar fyre steget tek til. Den klassa ber romet sitt
sjølv (`74-timeseriar.css`).

Og hugs kva `.notat` finst for: i ei fleksispalte legg **kvar** margin seg
attåt gapet i staden for å falla saman med det. Difor ber korkje gruppa eller
merknaden noko sjølv. Tali og målingane stend i ARKET §6.

### Kva ein merknad ikkje er

`.merknad` er sagt **fyre** handlingi. Svaret **etter** handlingi er `.svar`
(og `.svar.gale` når det gjekk gale). `#gruppefeil` i `admin-users-table.html`
tok `.merknad` med `role="alert"` for ei feilmelding etter eit trykk — han fekk
raud strek i margen og eit romsystem laga for noko heilt anna. Han er `.svar
gale` no. Tek du klassa, tek du regelen med.

### Eit tridje slag

Treng du ein tredje variant: sjå etter um `.merknad` med ein annan
`--merknadsfarge` gjer det fyrst. Gjer han det, so er det **alt** det nye
slaget hev lov til å endra. Det ber ikkje eigne margar, det stend i ein
`.notat` med emnet sitt som dei tvo hine, og det stend i `/arket` ved sida av
deim fyre det gjeng ut på ei sida. Fargen er den einaste skilnaden
millom tvo slag merknad; alt anna er den same tingen.
