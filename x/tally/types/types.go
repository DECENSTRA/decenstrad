package types

import (
	"fmt"
)

// BallotTally captures aggregated counts reported by a precinct.
type BallotTally struct {
	ContestID    string
	PrecinctID   string
	OptionCounts map[string]uint64
	Method       string
}

// ContestTallySummary tracks reporting progress for a contest.
type ContestTallySummary struct {
	ContestID          string
	TotalPrecincts     uint64
	SubmittedPrecincts uint64
	OptionTotals       map[string]uint64
}

// State captures the module state for snapshotting.
type State struct {
	PrecinctTallies []BallotTally         `json:"precinct_tallies"`
	Summaries       []ContestTallySummary `json:"summaries"`
}

// ValidateBallotTally ensures the tallies carry required metadata.
func ValidateBallotTally(tally BallotTally) error {
	switch {
	case tally.ContestID == "":
		return fmt.Errorf("contest id is required")
	case tally.PrecinctID == "":
		return fmt.Errorf("precinct id is required")
	case len(tally.OptionCounts) == 0:
		return fmt.Errorf("option counts are required")
	}

	for option := range tally.OptionCounts {
		if option == "" {
			return fmt.Errorf("option identifier cannot be empty")
		}
	}
	return nil
}

// CopyBallotTally returns a deep copy of the ballot tally.
func CopyBallotTally(in BallotTally) BallotTally {
	out := BallotTally{
		ContestID:    in.ContestID,
		PrecinctID:   in.PrecinctID,
		Method:       in.Method,
		OptionCounts: make(map[string]uint64, len(in.OptionCounts)),
	}
	for option, count := range in.OptionCounts {
		out.OptionCounts[option] = count
	}
	return out
}

// CopyContestSummary returns a deep copy of the summary.
func CopyContestSummary(in ContestTallySummary) ContestTallySummary {
	out := ContestTallySummary{
		ContestID:          in.ContestID,
		TotalPrecincts:     in.TotalPrecincts,
		SubmittedPrecincts: in.SubmittedPrecincts,
		OptionTotals:       make(map[string]uint64, len(in.OptionTotals)),
	}
	for option, count := range in.OptionTotals {
		out.OptionTotals[option] = count
	}
	return out
}
