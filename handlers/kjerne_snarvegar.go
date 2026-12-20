package handlers

// Snarvegar inn i kjerna.
//
// Kjerna er maskineriet: økti, malane, umsetjingi, klokka, vakti. Ho ligg
// i si eigi pakka av di ho ikkje veit noko um korkje elev, administrasjon
// eller innsjekk — og skal ikkje få vita det.
//
// Denne fila er grensa, skrivi ut. Ho let dei fire og fyrti handsamarane
// kalla `t(...)` og `sidedata(...)` som fyrr, i staden for at 860
// kallstader skulde skrivast um til `web.T(...)`. Namnet til venstre er
// det huset alltid hev bruka; namnet til høgre er det kjerna ber utetter.
//
// Naar elev/, admin/ og innsjekk/ vert eigne pakkar, fær kvar av dei si
// eigi utgaave av denne lista — same fila, same rekkjefylgd. Det er
// meininga: kvar kontekst skal sjaa likeins ut innanfraa.
//
// web.OsloLoc stend ikkje her. Han er ein *variabel* som main set, og ein
// alias hadde teke ein kopi av honom medan han endaa var nil.

import "kjernekraft/handlers/web"

// Typar.
type (
	bufra           = web.BufferedResponseWriter
	Localization    = web.Localization
	Sidenykel       = web.PageID
	TemplateManager = web.TemplateManager
)

// Funksjonar og verd.
var (
	bremsaPå               = web.BremsaPå
	brukaren               = web.UserFromContext
	CSRF                   = web.CSRF
	CSRFToken              = web.CSRFToken
	ClearUserSession       = web.ClearUserSession
	etter                  = web.IsAfter
	fyre                   = web.IsBefore
	GetLanguageFromRequest = web.GetLanguageFromRequest
	GetLocalization        = web.GetLocalization
	GetTemplateManager     = web.GetTemplateManager
	GetUserFromSession     = web.GetUserFromSession
	InitializeSessionStore = web.InitializeSessionStore
	IsAdmin                = web.IsAdmin
	IsDevelopment          = web.IsDevelopment
	IsLoggedIn             = web.IsLoggedIn
	IsValidLanguage        = web.IsValidLanguage
	clientKey              = web.RateLimitKey
	LastUmsetjingarPåNytt  = web.LastUmsetjingarPåNytt
	withUser               = web.WithUserContext
	oslo                   = web.Oslo
	Recoverer              = web.Recoverer
	RegistrerMalfunksjonar = web.RegistrerMalfunksjonar
	RequireAdmin           = web.RequireAdmin
	RequireAuth            = web.RequireAuth
	RequireDevelopment     = web.RequireDevelopment
	sessionIsAdmin         = web.SessionIsAdmin
	sessionUserID          = web.SessionUserID
	sessionUserName        = web.SessionUserName
	SetLanguageCookie      = web.SetLanguageCookie
	SetUserInSession       = web.SetUserInSession
	sidedata               = web.PageData
	skjemaTal              = web.SkjemaTal
	svarFeil               = web.WriteError
	svarFeilMelding        = web.WriteErrorMessage
	t                      = web.T
	URL                    = web.URL
	teiknFragment          = web.RenderPartial
	teiknFragmentFrå       = web.RenderPartialFrom
	renderPage             = web.RenderPage
	veggklokka             = web.WallClock
	loginAttempts          = web.Innloggingsfreistnader
	SidaAdmin              = web.SidaAdmin
	SidaArket              = web.SidaArket
	SidaBetaling           = web.SidaBetaling
	SidaGloymtPassord      = web.SidaGloymtPassord
	SidaHeim               = web.SidaHeim
	SidaInnlogging         = web.SidaInnlogging
	SidaInnsjekk           = web.SidaInnsjekk
	SidaKlippekort         = web.SidaKlippekort
	SidaMedlemskap         = web.SidaMedlemskap
	SidaProfil             = web.SidaProfil
	SidaRegistrering       = web.SidaRegistrering
	SidaTestdata           = web.SidaTestdata
	SidaTimeplan           = web.SidaTimeplan
	SidaVilkaar            = web.SidaVilkaar
	NyMalstyrar            = web.NewTemplateManager
	SvarJSON               = web.WriteJSON
	SvarJSONStatus         = web.WriteJSONStatus
	SvarFeil               = web.WriteError
	SvarFeilMelding        = web.WriteErrorMessage
	TeiknBitMedStoda       = web.RenderPartialWithStatus
)
