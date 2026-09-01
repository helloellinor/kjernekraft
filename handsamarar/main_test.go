package handsamarar

import (
	"os"
	"testing"

	"kjernekraft/handsamarar/kjerne"
)

// Umsetjingane vert lesne éin gong, fyre kva prøva som helst gjeng.
//
// Dei vart ikkje det fyrr. Kvar prøva som trong ord tok deim frå den
// globale samlingi, og samlingi vart fylt av *ei onnor prøvefil* som
// tilfeldigvis gjekk fyrst — sikraUmsetjingar i merkedag_test.go.
//
// Det heldt so lenge alt låg i same pakka. Då merkedag_test.go fylgde
// merket inn i vising/, stod TestSkjemaetFylgjerSerienOgTalet og
// TestGrunnenTilStengdeFeltErEinMerknad utan ord — og dei hadde aldri
// bede um deim sjølve. Dei gjekk grønt på ein sideverknad frå ein nabo.
//
// Ein prøvepakke skal ikkje ha ei rekkjefylgd. Difor her, ein gong, for
// alle: `mål` ligg i rota, og pakkekatalogen er eit steg ned.
func TestMain(m *testing.M) {
	kjerne.LesUmsetjingarFrå("../mål")
	os.Exit(m.Run())
}
