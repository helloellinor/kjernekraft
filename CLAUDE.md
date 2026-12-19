Before changing any template, stylesheet or UI handler, read docs/ARKET.md. It is binding.

## Meldeplikta til Tilstand

Kvar gong dette prosjektet startar ein ny instans eller opnar ein ny port —
òg mellombels test-instansar — skal Tilstand (studiooversikta på
http://localhost:8100) få melding, så oversikta alltid stemmer:

    tilstand meld <namn> http://localhost:<port> "<kva det er>"

Når instansen er borte for godt: `tilstand gløym <namn>`. Oversikt i terminalen:
`tilstand`. Faste portar står i portskjemaet på wikisida «Tilstand» (wikien køyrer på
port 8092). Ta aldri ein port i kundebandet 8101–8199 for hand — bruk
`tilstand reserver <namn>`.

Gje kvart innslag ein `kategori` (POST /meld med feltet `kategori`; på heim
`kategori=…` i `~/snoggvev/tilstand/heim/heim.conf`): Bruer, Tenester,
Nettstader, Tunnelar, Jobbar, Tryggjingar, Verktøy, Utvikling eller Kundar.
Tilstand grupperer ljosa på kvar maskin etter han.

### Saker: feil og manglar

Ein feil eller ein mangel du finn i appen men ikkje rettar no, skal loggførast i
Tilstand, ikkje berre nemnast i svaret:

    TILSTAND_KJELDE=claude tilstand sak <prosjekt> feil|mangel "tittel" ["detaljar"] [flate]

`tilstand saker <prosjekt>` syner dei opne. Når du rettar ei sak: `tilstand retta
<nr> "kva og korleis prøva"`, aldri `lukk`: brukaren stadfester sjølv med D på
/saker (A = lever endå). Sjå wikisida «Tilstand», bolken «Saker».

### Hald deg à jour

Første gong du brukar `tilstand` i ei økt: køyr `tilstand oppdater` først. Han byggjer
og startar Tilstand om att dersom kjelda (`~/snoggvev/tilstand/`) er nyare enn
binæren som køyrer — andre agentar kan ha utvida verktøyet sidan sist. Kva
som er nytt, står i `~/snoggvev/tilstand/ENDRINGAR.md`.

### Løyve til å utvida Tilstand

Treng du funksjonalitet Tilstand ikkje har, har du løyve til å byggja henne inn
(`~/snoggvev/tilstand/main.go`). Pliktene som følgjer med:

1. Les `~/snoggvev/tilstand/ENDRINGAR.md` og `main.go` **først** — det du treng
   finst kanskje alt, og to halvt like løysingar er verre enn éi.
2. Rør ikkje sjølvsjekk-vernet (HEAD svarar utan å sjekka; eiga adresse blir
   merkt oppe utan nettkall) — det står der etter ei trådbombe. Sjå
   Maskinboka §11b på wikien.
3. Berre standardbiblioteket; standard nynorsk i tekst og kommentarar.
4. Etterpå: skriv éi linje i `ENDRINGAR.md`, oppdater wikisida «Tilstand», og
   køyr `tilstand oppdater`.

### Vevet

Prosjektet høyrer til eit vev av skylde prosjekt (`~/snoggvev/vevar.conf`;
`tilstand vis <prosjekt>` syner vevet og systerprosjekta). Les CLAUDE.md og
README i systerprosjekta før du byggjer noko som rører dei — bruk det dei
alt har, og byggj det nye slik at dei kan bruka det òg. Eitt vev, ikkje
fleire vegar.

### Det du ikkje treng melda

Gitframdrifta (ureine filer, upusha commitar) og Claude-øktene les Tilstand
sjølv, live frå repoa og transkripsjonane — dei treng inga melding og kan
aldri bli stale. Brukaren ser dei på tavla, så ikkje rapporter git-tilstand
i samtalen; berre instansar og portar krev aktiv melding.
