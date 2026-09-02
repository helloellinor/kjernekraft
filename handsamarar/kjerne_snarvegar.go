package handsamarar

// Snarvegar inn i kjerna.
//
// Kjerna er maskineriet: økti, malane, umsetjingi, klokka, vakti. Ho ligg
// i si eigi pakka av di ho ikkje veit noko um korkje elev, administrasjon
// eller innsjekk — og skal ikkje få vita det.
//
// Denne fila er grensa, skrivi ut. Ho let dei fire og fyrti handsamarane
// kalla `t(...)` og `sidedata(...)` som fyrr, i staden for at 860
// kallstader skulde skrivast um til `kjerne.T(...)`. Namnet til venstre er
// det huset alltid hev bruka; namnet til høgre er det kjerna ber utetter.
//
// Naar elev/, admin/ og innsjekk/ vert eigne pakkar, fær kvar av dei si
// eigi utgaave av denne lista — same fila, same rekkjefylgd. Det er
// meininga: kvar kontekst skal sjaa likeins ut innanfraa.
//
// kjerne.OsloLoc stend ikkje her. Han er ein *variabel* som main set, og ein
// alias hadde teke ein kopi av honom medan han endaa var nil.

import "kjernekraft/handsamarar/kjerne"

// Typar.
type (
	bufra           = kjerne.Bufra
	Localization    = kjerne.Localization
	Sidenykel       = kjerne.Sidenykel
	TemplateManager = kjerne.TemplateManager
)

// Funksjonar og verd.
var (
	bremsaPå               = kjerne.BremsaPå
	brukaren               = kjerne.Brukaren
	CSRF                   = kjerne.CSRF
	CSRFToken              = kjerne.CSRFToken
	ClearUserSession       = kjerne.ClearUserSession
	etter                  = kjerne.Etter
	fyre                   = kjerne.Fyre
	GetLanguageFromRequest = kjerne.GetLanguageFromRequest
	GetLocalization        = kjerne.GetLocalization
	GetTemplateManager     = kjerne.GetTemplateManager
	GetUserFromSession     = kjerne.GetUserFromSession
	InitializeSessionStore = kjerne.InitializeSessionStore
	IsAdmin                = kjerne.IsAdmin
	IsDevelopment          = kjerne.IsDevelopment
	IsLoggedIn             = kjerne.IsLoggedIn
	IsValidLanguage        = kjerne.IsValidLanguage
	clientKey              = kjerne.KlientNykel
	LastUmsetjingarPåNytt  = kjerne.LastUmsetjingarPåNytt
	withUser               = kjerne.MedBrukar
	oslo                   = kjerne.Oslo
	Recoverer              = kjerne.Recoverer
	RegistrerMalfunksjonar = kjerne.RegistrerMalfunksjonar
	RequireAdmin           = kjerne.RequireAdmin
	RequireAuth            = kjerne.RequireAuth
	RequireDevelopment     = kjerne.RequireDevelopment
	sessionIsAdmin         = kjerne.SessionIsAdmin
	sessionUserID          = kjerne.SessionUserID
	sessionUserName        = kjerne.SessionUserName
	SetLanguageCookie      = kjerne.SetLanguageCookie
	SetUserInSession       = kjerne.SetUserInSession
	sidedata               = kjerne.Sidedata
	skjemaTal              = kjerne.SkjemaTal
	svarFeil               = kjerne.SvarFeil
	svarFeilMelding        = kjerne.SvarFeilMelding
	t                      = kjerne.T
	teiknFragment          = kjerne.TeiknFragment
	teiknFragmentFrå       = kjerne.TeiknFragmentFrå
	renderPage             = kjerne.TeiknSida
	veggklokka             = kjerne.Veggklokka
	loginAttempts          = kjerne.Innloggingsfreistnader
	SidaAdmin              = kjerne.SidaAdmin
	SidaArket              = kjerne.SidaArket
	SidaBetaling           = kjerne.SidaBetaling
	SidaGloymtPassord      = kjerne.SidaGloymtPassord
	SidaHeim               = kjerne.SidaHeim
	SidaInnlogging         = kjerne.SidaInnlogging
	SidaInnsjekk           = kjerne.SidaInnsjekk
	SidaKlippekort         = kjerne.SidaKlippekort
	SidaMedlemskap         = kjerne.SidaMedlemskap
	SidaProfil             = kjerne.SidaProfil
	SidaRegistrering       = kjerne.SidaRegistrering
	SidaTestdata           = kjerne.SidaTestdata
	SidaTimeplan           = kjerne.SidaTimeplan
	SidaVilkaar            = kjerne.SidaVilkaar
	NyMalstyrar            = kjerne.NyMalstyrar
	SvarJSON               = kjerne.SvarJSON
	SvarJSONStatus         = kjerne.SvarJSONStatus
	SvarFeil               = kjerne.SvarFeil
	SvarFeilMelding        = kjerne.SvarFeilMelding
	TeiknBitMedStoda       = kjerne.TeiknBitMedStoda
)
