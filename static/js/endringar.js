// Ulagra endringar.
//
// Kvart felt merkjer seg sjølv når det er ulikt det som er lagra, og
// dokka nedst ber handlinga. Ingen tekst seier «du har ulagra
// endringar» — feltet *ser* endra ut, og det er nok.
//
// Dette låg i profil.js og kunne berre profilen: han slo opp #profil og
// #lagre-dokk med id. No tek han kvart skjema som er merkt
// `data-endringar` og finn dokka si gjennom `data-dokk`. Prisane i
// administrasjonen er den andre bruken.
(function () {
    "use strict";

    [].slice.call(document.querySelectorAll("form[data-endringar]")).forEach(start);

    // Ulagra endringar og htmx-navigasjon.
    //
    // `beforeunload` nedanfor fangar berre *ekte* navigasjon. Fanone i
    // administrasjonen er `hx-boost`-lenkjor: htmx byter bolken ut og
    // dokumentet vert aldri lasta ut, so vakti fyrde aldri. Ein kunde
    // endra ein pris, trykkja «Folk», og missa alt utan eit ord.
    //
    // `htmx:confirm` er htmx si eigi grind, og han fyrer fyre *kvar*
    // soknad — ikkje berre der `hx-confirm` stend. Me stengjer honom
    // medan ei dokk stend open, og slepper soknaden fram att med
    // `issueRequest()` når brukaren hev svara.
    //
    // Berre lenkjor. Bolkar som hentar seg sjølve — reglane,
    // klippekortprisane, påmeldingslista — er `div`-ar og `form`-ar, og
    // dei skal ikkje spyrja um noko. Ein tab-byte er ein <a>.
    document.body.addEventListener("htmx:confirm", function (e) {
        var el = e.detail && e.detail.elt;
        if (!el || el.tagName !== "A") return;

        var opne = opneDokker();
        if (!opne.length) return;

        e.preventDefault();
        if (window.confirm(opne[0].dataset.aatvaring || "")) {
            // Dokkene fylgjer bolken ut uansett; me gøymer deim so
            // ikkje neste soknad i same byte spør um att.
            opne.forEach(function (d) { d.hidden = true; });
            e.detail.issueRequest(true);
        }
    });

    function opneDokker() {
        return [].slice.call(document.querySelectorAll(".endringsdokk"))
            .filter(function (d) { return !d.hidden; });
    }

    // Skjema som kjem inn etter at sida er lasta — reglane og
    // klippekortprisane hentar seg sjølve — lyt startast når dei kjem.
    document.body.addEventListener("htmx:afterSwap", function (e) {
        [].slice.call(e.target.querySelectorAll("form[data-endringar]")).forEach(function (f) {
            if (!f.dataset.starta) start(f);
        });
    });

    function start(skjema) {
    skjema.dataset.starta = "1";
    var dokk = document.getElementById(skjema.dataset.dokk);
    if (!dokk) return;

    var tal = dokk.querySelector(".endringstal");
    var angra = dokk.querySelector("[data-angra]");
    // `data-ikkje-endring` held eit felt utanfor teljingi.
    //
    // Ikkje kvart felt i eit skjema er ei endring. Timestyringa hev ein
    // rad som *verkar* paa dei merkte dagane — ein dato, eit vikarnamn —
    // og det du skriv der er ikkje noko som skal lagrast i seg sjølv;
    // det er reiskapen som set merket. Utan unntaket sa dokka «2
    // endringar» av at du hadde skrive eit namn i verktyet.
    var utan = ":not([data-ikkje-endring])";
    var felt = [].slice.call(skjema.querySelectorAll(
        "input:not([type=hidden])" + utan + ", select" + utan + ", textarea" + utan));

    // Felt som kjem til etter at sida er lasta — ein ny prisrad, til
    // dømes — lyt takast med. Utan dette kunne ein fylle ut ein ny rad
    // og dokka sa framleis ingenting.
    skjema.addEventListener("endringar:nye", function () {
        [].slice.call(skjema.querySelectorAll(
            "input:not([type=hidden])" + utan + ", input[data-tel], select" + utan
            + ", textarea" + utan))
            .forEach(function (f) {
                if (felt.indexOf(f) !== -1) return;
                // Ein ny rad er ei endring i seg sjølv, so det lagra
                // verdet er «fanst ikkje» og ikkje det som står i feltet.
                f.dataset.lagra = "\u0000";
                felt.push(f);
            });
        maal();
    });

    // Yverskrifta er ein contenteditable <h1> og ikkje eit <input>, av
    // di ho skal brjota som all annan tekst paa sida. Ho speglar seg inn
    // i eit løynt felt, so skjemaet sender det same som fyrr.
    var speglar = [].slice.call(skjema.querySelectorAll("[data-speil]"));
    speglar.forEach(function (el) {
        var maal = document.getElementById(el.dataset.speil);
        if (!maal) return;
        felt.push(maal);

        function spegla() {
            // Eitt namn er éi linja. Lima ein inn fleire, vert dei til
            // mellomrom — teksti gjeng ikkje tapt, ho vert berre ei linja.
            var t = el.textContent.replace(/\s+/g, " ").trim();
            maal.value = t;
            maal.dispatchEvent(new Event("input", { bubbles: true }));
        }

        el.addEventListener("input", spegla);
        el.addEventListener("blur", function () {
            var t = el.textContent.replace(/\s+/g, " ").trim();
            if (el.textContent !== t) el.textContent = t;
            spegla();
        });
        // Linjeskift i eit namn er ikkje ei linja til, det er slutten.
        el.addEventListener("keydown", function (e) {
            if (e.key === "Enter") { e.preventDefault(); el.blur(); }
        });
        // Der plaintext-only ikkje finst, lyt me sjølve halda det reint.
        el.addEventListener("paste", function (e) {
            if (el.getAttribute("contenteditable") === "plaintext-only") return;
            e.preventDefault();
            var t = (e.clipboardData || window.clipboardData).getData("text");
            document.execCommand("insertText", false, t.replace(/\s+/g, " "));
        });
    });

    // Det som stod der daa sida vart lasta. Det er *dette* eit felt vert
    // samanlikna med — ikkje med seg sjølv for eit augneblink sidan.
    felt.forEach(function (f) {
        f.dataset.lagra = f.type === "checkbox" ? String(f.checked) : f.value;
    });

    function endra(f) {
        return (f.type === "checkbox" ? String(f.checked) : f.value) !== f.dataset.lagra;
    }

    function maal() {
        var n = 0;
        // Ein ny rad er *éi* endring, ikkje fire. Felt inne i noko som
        // er merkt `data-eitt` vert talde som ein ting — elles sa dokka
        // «4 endringar» av eitt nytt medlemskap.
        var eitt = [];
        felt = felt.filter(function (f) { return f.isConnected; });
        felt.forEach(function (f) {
            var e = endra(f);
            // Eit løynt felt kann ikkje syna at det er endra; merket
            // gjeng paa det som er synleg i staden.
            var synleg = f.dataset.visast ? document.getElementById(f.dataset.visast) : f;
            if (synleg) synleg.classList.toggle("endra", e);
            if (!e) return;
            var samla = f.closest("[data-eitt]");
            if (samla) {
                if (eitt.indexOf(samla) === -1) { eitt.push(samla); n++; }
                return;
            }
            n++;
        });

        dokk.hidden = n === 0;
        if (n) {
            tal.textContent = n === 1
                ? tal.dataset.ein
                : (tal.dataset.fleire || "%d").replace("%d", n);
        }
        document.documentElement.style.setProperty(
            "--dokkhogd", dokk.hidden ? "0px" : dokk.offsetHeight + "px");
    }

    skjema.addEventListener("input", maal);
    skjema.addEventListener("change", maal);

    angra.addEventListener("click", function () {
        // Ein ny rad finst ikkje i det lagra. Å angre han er å ta han
        // bort — ikkje å setje felta hans attende til noko.
        //
        // Dette var ein reell feil: det «lagra» verdet for eit nytt felt
        // er eit merke som tyder «fanst ikkje» (\u0000), og angre skreiv
        // det merket *inn i feltet*. Trykte du så Lagre, sende skjemaet
        // eit namn som var eit NUL-teikn, og tenaren laga eit medlemskap
        // som heitte det.
        [].slice.call(skjema.querySelectorAll("[data-nyrad]")).forEach(function (rad) {
            rad.remove();
        });
        felt = felt.filter(function (f) { return f.isConnected; });

        felt.forEach(function (f) {
            if (f.type === "checkbox") f.checked = f.dataset.lagra === "true";
            else f.value = f.dataset.lagra;
            if (f.dataset.visast) {
                var synleg = document.getElementById(f.dataset.visast);
                if (synleg) synleg.textContent = f.dataset.lagra;
            }
        });

        // Slettemerke er òg noko som skal takast attende.
        [].slice.call(skjema.querySelectorAll("input[data-tel]")).forEach(function (m) {
            // Rada merket sit i. Ho var `.prislapp` og ingen ting anna
            // her — skriptet kunde berre prisane. Timestyringa merkjer
            // ein dag paa same vis, og eit merke som ikkje let seg
            // angra er verre enn ikkje noko merke.
            var rad = m.closest(".prislapp, .dagrad");
            if (rad) rad.classList.remove("slettast", "avlyst");
            m.remove();
        });
        felt = felt.filter(function (f) { return f.isConnected; });

        maal();
    });

    // Ei aatvaring fraa nettlesaren om ein gjeng fraa sida med ulagra
    // endringar. Feltet og dokka syner det medan du er her; dette er for
    // den som gjeng sin veg utan aa sjaa etter.
    window.addEventListener("beforeunload", function (e) {
        if (!dokk.hidden) { e.preventDefault(); e.returnValue = ""; }
    });
    skjema.addEventListener("submit", function () {
        dokk.hidden = true;   // slepp aatvaringi naar ein *lagrar*
    });

    maal();
    }
})();
