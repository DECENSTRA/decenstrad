package keeper_test

import (
	"testing"

	"github.com/DECENSTRA/decenstrad/x/precinct/keeper"
	"github.com/DECENSTRA/decenstrad/x/precinct/types"
)

func TestRegisterPrecinct(t *testing.T) {
	k := keeper.NewKeeper()

	record := types.Precinct{
		ID:           "P-001",
		Name:         "Barangay 1",
		Jurisdiction: "City A",
		Registrar:    "Comelec",
		PublicKey:    "pk1",
	}

	stored, err := k.RegisterPrecinct(record)
	if err != nil {
		t.Fatalf("register precinct failed: %v", err)
	}

	if stored != record {
		t.Fatalf("stored record mismatch: %+v", stored)
	}

	if _, err := k.RegisterPrecinct(record); err == nil {
		t.Fatalf("expected duplicate registration error")
	}

	list := k.ListPrecincts()
	if len(list) != 1 || list[0].ID != record.ID {
		t.Fatalf("unexpected precinct list: %+v", list)
	}

	found, ok := k.GetPrecinct(record.ID)
	if !ok || found.ID != record.ID {
		t.Fatalf("expected precinct lookup to succeed")
	}
}

func TestRegisterPrecinctValidation(t *testing.T) {
	k := keeper.NewKeeper()
	if _, err := k.RegisterPrecinct(types.Precinct{}); err == nil {
		t.Fatalf("expected validation error for empty precinct")
	}
}
