package keeper_test

import (
	"reflect"
	"testing"

	"github.com/DECENSTRA/decenstrad/x/tally/keeper"
	"github.com/DECENSTRA/decenstrad/x/tally/types"
)

func TestSubmitTallyAggregatesCounts(t *testing.T) {
	k := keeper.NewKeeper()
	k.ConfigureContest("contest-1", 2)

	summary, err := k.SubmitTally(types.BallotTally{
		ContestID:  "contest-1",
		PrecinctID: "precinct-1",
		OptionCounts: map[string]uint64{
			"alice": 120,
			"bob":   80,
		},
	})
	if err != nil {
		t.Fatalf("submit tally failed: %v", err)
	}

	if summary.SubmittedPrecincts != 1 || summary.OptionTotals["alice"] != 120 || summary.OptionTotals["bob"] != 80 {
		t.Fatalf("unexpected summary after first tally: %+v", summary)
	}

	summary, err = k.SubmitTally(types.BallotTally{
		ContestID:  "contest-1",
		PrecinctID: "precinct-2",
		OptionCounts: map[string]uint64{
			"alice": 60,
			"bob":   40,
		},
	})
	if err != nil {
		t.Fatalf("submit tally failed: %v", err)
	}

	if summary.SubmittedPrecincts != 2 || summary.OptionTotals["alice"] != 180 || summary.OptionTotals["bob"] != 120 {
		t.Fatalf("unexpected summary after second tally: %+v", summary)
	}

	summary, err = k.SubmitTally(types.BallotTally{
		ContestID:  "contest-1",
		PrecinctID: "precinct-2",
		OptionCounts: map[string]uint64{
			"alice": 70,
			"bob":   50,
		},
	})
	if err != nil {
		t.Fatalf("submit tally update failed: %v", err)
	}

	if summary.SubmittedPrecincts != 2 || summary.OptionTotals["alice"] != 190 || summary.OptionTotals["bob"] != 130 {
		t.Fatalf("unexpected summary after update: %+v", summary)
	}
}

func TestSubmitTallyValidation(t *testing.T) {
	k := keeper.NewKeeper()
	if _, err := k.SubmitTally(types.BallotTally{}); err == nil {
		t.Fatalf("expected validation error for empty tally")
	}
	if _, err := k.SubmitTally(types.BallotTally{
		ContestID:    "contest-1",
		PrecinctID:   "precinct-1",
		OptionCounts: map[string]uint64{},
	}); err == nil {
		t.Fatalf("expected error for empty option counts")
	}
}

func TestStateRoundTrip(t *testing.T) {
	k := keeper.NewKeeper()
	k.ConfigureContest("contest-1", 2)
	k.ConfigureContest("contest-2", 1)

	if _, err := k.SubmitTally(types.BallotTally{
		ContestID:  "contest-1",
		PrecinctID: "precinct-1",
		OptionCounts: map[string]uint64{
			"alice": 10,
		},
	}); err != nil {
		t.Fatalf("submit tally failed: %v", err)
	}
	if _, err := k.SubmitTally(types.BallotTally{
		ContestID:  "contest-2",
		PrecinctID: "precinct-2",
		OptionCounts: map[string]uint64{
			"yes": 5,
		},
	}); err != nil {
		t.Fatalf("submit tally failed: %v", err)
	}

	state := k.State()

	restored := keeper.NewKeeper()
	if err := restored.LoadState(state); err != nil {
		t.Fatalf("load state failed: %v", err)
	}

	if !reflect.DeepEqual(state, restored.State()) {
		t.Fatalf("state mismatch after restore")
	}
}
