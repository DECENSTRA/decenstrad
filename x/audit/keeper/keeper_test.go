package keeper_test

import (
	"testing"

	"github.com/DECENSTRA/decenstrad/x/audit/keeper"
	"github.com/DECENSTRA/decenstrad/x/audit/types"
)

func TestRecordAndQueryAudit(t *testing.T) {
	k := keeper.NewKeeper()

	for i := 0; i < 3; i++ {
		record := types.AuditRecord{
			ID:          string(rune('a' + i)),
			Module:      "voting",
			ReferenceID: "contest-1",
			Action:      "SUBMIT_BALLOT",
			Actor:       "precinct-1",
			Timestamp:   uint64(i + 1),
		}
		if _, err := k.RecordAudit(record); err != nil {
			t.Fatalf("record audit failed: %v", err)
		}
	}

	records := k.QueryAuditTrail("voting", "contest-1", 1, 1)
	if len(records) != 1 || records[0].ID != "b" {
		t.Fatalf("unexpected paginated records: %+v", records)
	}
}

func TestRecordAuditValidation(t *testing.T) {
	k := keeper.NewKeeper()
	if _, err := k.RecordAudit(types.AuditRecord{}); err == nil {
		t.Fatalf("expected validation error for empty audit record")
	}
}

func TestAuditStateRoundTrip(t *testing.T) {
	k := keeper.NewKeeper()
	if _, err := k.RecordAudit(types.AuditRecord{
		ID:          "a",
		Module:      "precinct",
		ReferenceID: "precinct-1",
		Action:      "REGISTER",
		Actor:       "operator",
	}); err != nil {
		t.Fatalf("record audit failed: %v", err)
	}

	state := k.State()

	restored := keeper.NewKeeper()
	if err := restored.LoadState(state); err != nil {
		t.Fatalf("load state failed: %v", err)
	}

	if len(restored.QueryAuditTrail("precinct", "precinct-1", 0, 0)) != 1 {
		t.Fatalf("expected one record after restore")
	}
}
