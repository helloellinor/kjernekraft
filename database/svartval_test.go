package database

import (
	"errors"
	"testing"
	"time"
)

// Lista er ikkje låsen. Black stend ikkje i nokor lista ein kann velja
// or, men id-en er eit skjemafelt, og kven som helst kann senda eit. Dei
// tvo vegane som skriv ei rad i user_memberships skal båe segja nei.
func TestSvartMedlemskapKannIkkjeVeljast(t *testing.T) {
	db := prøvebase(t)
	var svart int64
	if err := db.Conn.QueryRow(
		`SELECT id FROM memberships WHERE name = ?`, SvartMedlemskap).Scan(&svart); err != nil {
		t.Fatalf("Black finst ikkje: %v", err)
	}
	res, err := db.Conn.Exec(`
		INSERT INTO memberships (name, price, commitment_months, is_student_senior,
		                         is_special_offer, description, features, active, skjult)
		VALUES ('Ingen binding', 125000, 0, FALSE, FALSE, '', '[]', TRUE, FALSE)`)
	if err != nil {
		t.Fatalf("oppsettet: %v", err)
	}
	vanleg, _ := res.LastInsertId()

	utan := lagBrukar(t, db, "Una")
	if err := db.AddUserMembership(utan, svart); !errors.Is(err, ErrSkjultMedlemskap) {
		t.Errorf("AddUserMembership med Black: venta ErrSkjultMedlemskap, fekk %v", err)
	}
	if m, _ := db.GetUserMembership(utan); m != nil {
		t.Errorf("ho fekk %q utan løyve", m.Membership.Name)
	}

	med := lagBrukar(t, db, "Mia")
	if err := db.AddUserMembership(med, vanleg); err != nil {
		t.Fatalf("AddUserMembership: %v", err)
	}
	if kann, _ := db.KannByteMedlemskap(med, svart, time.Now()); kann {
		t.Error("KannByteMedlemskap sa ja til Black")
	}
	if err := db.ChangeUserMembership(med, svart); !errors.Is(err, ErrSkjultMedlemskap) {
		t.Errorf("ChangeUserMembership til Black: venta ErrSkjultMedlemskap, fekk %v", err)
	}
	if m, _ := db.GetUserMembership(med); m == nil || m.Membership.Name != "Ingen binding" {
		t.Errorf("medlemskapet hennar skulde standa urørt, er %+v", m)
	}
}
