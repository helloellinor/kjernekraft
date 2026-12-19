package handsamarar

import (
	"testing"

	"kjernekraft/models"
)

// Black fylgjer eit løyve og kann ikkje veljast. Bytelista vart bygd or
// alle aktive medlemskap utan å sjå på flagget, so han stod der til 0 kr
// med ein «Byt til dette»-knapp.
func TestBytelistaSynerIkkjeSkjulteMedlemskap(t *testing.T) {
	alle := []models.Membership{
		{ID: 1, Name: "Black", Price: 0, Active: true, Skjult: true},
		{ID: 2, Name: "Ingen binding", Price: 125000, Active: true},
	}
	val := switchOptions("nn", alle, nil, false, nil)
	if len(val) != 1 {
		t.Fatalf("venta eitt val, fekk %d: %+v", len(val), val)
	}
	if val[0].ID != 2 {
		t.Errorf("venta det vanlege medlemskapet, fekk id %d", val[0].ID)
	}
}
