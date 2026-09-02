Before changing any template, stylesheet or UI handler, read docs/ARKET.md. It is binding.

## Meldeplikta til navet

Kvar gong dette prosjektet startar ein ny instans eller opnar ein ny port —
òg mellombels test-instansar — skal navet (studiooversikta på
http://localhost:8100) få melding, så oversikta alltid stemmer:

    nav meld <namn> http://localhost:<port> "<kva det er>"

Når instansen er borte for godt: `nav gløym <namn>`. Oversikt i terminalen:
`nav`. Faste portar står i portskjemaet på wikisida «Navet» (wikien køyrer på
port 8092). Ta aldri ein port i kundebandet 8101–8199 for hand — bruk
`nav reserver <namn>`.

### Hald deg à jour

Første gong du brukar `nav` i ei økt: køyr `nav oppdater` først. Han byggjer
og startar navet om att dersom kjelda (`~/snoggvev/navet/`) er nyare enn
binæren som køyrer — andre agentar kan ha utvida verktøyet sidan sist. Kva
som er nytt, står i `~/snoggvev/navet/ENDRINGAR.md`.

### Løyve til å utvida navet

Treng du funksjonalitet navet ikkje har, har du løyve til å byggja henne inn
(`~/snoggvev/navet/main.go`). Pliktene som følgjer med:

1. Les `~/snoggvev/navet/ENDRINGAR.md` og `main.go` **først** — det du treng
   finst kanskje alt, og to halvt like løysingar er verre enn éi.
2. Rør ikkje sjølvsjekk-vernet (HEAD svarar utan å sjekka; eiga adresse blir
   merkt oppe utan nettkall) — det står der etter ei trådbombe. Sjå
   Maskinboka §11b på wikien.
3. Berre standardbiblioteket; standard nynorsk i tekst og kommentarar.
4. Etterpå: skriv éi linje i `ENDRINGAR.md`, oppdater wikisida «Navet», og
   køyr `nav oppdater`.

### Det du ikkje treng melda

Gitframdrifta (ureine filer, upusha commitar) og Claude-øktene les navet
sjølv, live frå repoa og transkripsjonane — dei treng inga melding og kan
aldri bli stale. Brukaren ser dei på tavla, så ikkje rapporter git-tilstand
i samtalen; berre instansar og portar krev aktiv melding.
