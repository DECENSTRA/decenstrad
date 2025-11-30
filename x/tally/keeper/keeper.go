package keeper

import (
	"fmt"
	"sort"
	"sync"

	"github.com/DECENSTRA/decenstrad/x/tally/types"
)

// Keeper aggregates tallies per contest using in-memory storage.
type Keeper struct {
	mu        sync.RWMutex
	tallies   map[string]map[string]types.BallotTally
	summaries map[string]*types.ContestTallySummary
}

// NewKeeper returns an empty tally keeper.
func NewKeeper() *Keeper {
	return &Keeper{
		tallies:   make(map[string]map[string]types.BallotTally),
		summaries: make(map[string]*types.ContestTallySummary),
	}
}

// ConfigureContest sets the expected precinct count for a contest.
func (k *Keeper) ConfigureContest(contestID string, totalPrecincts uint64) {
	k.mu.Lock()
	defer k.mu.Unlock()

	summary, ok := k.summaries[contestID]
	if !ok {
		summary = &types.ContestTallySummary{
			ContestID:    contestID,
			OptionTotals: make(map[string]uint64),
		}
		k.summaries[contestID] = summary
	}
	summary.TotalPrecincts = totalPrecincts
}

// SubmitTally records precinct-level results and returns the updated summary.
func (k *Keeper) SubmitTally(tally types.BallotTally) (types.ContestTallySummary, error) {
	if err := types.ValidateBallotTally(tally); err != nil {
		return types.ContestTallySummary{}, err
	}

	k.mu.Lock()
	defer k.mu.Unlock()

	if _, ok := k.tallies[tally.ContestID]; !ok {
		k.tallies[tally.ContestID] = make(map[string]types.BallotTally)
	}

	contestTallies := k.tallies[tally.ContestID]
	previous, existed := contestTallies[tally.PrecinctID]
	contestTallies[tally.PrecinctID] = types.CopyBallotTally(tally)

	summary, ok := k.summaries[tally.ContestID]
	if !ok {
		summary = &types.ContestTallySummary{
			ContestID:    tally.ContestID,
			OptionTotals: make(map[string]uint64),
		}
		k.summaries[tally.ContestID] = summary
	}
	if summary.OptionTotals == nil {
		summary.OptionTotals = make(map[string]uint64)
	}

	if !existed {
		summary.SubmittedPrecincts++
	} else {
		for option, count := range previous.OptionCounts {
			summary.OptionTotals[option] -= count
			if summary.OptionTotals[option] == 0 {
				delete(summary.OptionTotals, option)
			}
		}
	}

	for option, count := range tally.OptionCounts {
		summary.OptionTotals[option] += count
	}

	return types.CopyContestSummary(*summary), nil
}

// Summary returns aggregate results for a contest.
func (k *Keeper) Summary(contestID string) (types.ContestTallySummary, bool) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	summary, ok := k.summaries[contestID]
	if !ok {
		return types.ContestTallySummary{}, false
	}
	return types.CopyContestSummary(*summary), true
}

// PrecinctTally returns the tally reported by a specific precinct.
func (k *Keeper) PrecinctTally(contestID, precinctID string) (types.BallotTally, bool) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	contestTallies, ok := k.tallies[contestID]
	if !ok {
		return types.BallotTally{}, false
	}
	tally, ok := contestTallies[precinctID]
	return types.CopyBallotTally(tally), ok
}

// State returns a deterministic snapshot of the keeper.
func (k *Keeper) State() types.State {
	k.mu.RLock()
	defer k.mu.RUnlock()

	contestIDs := make([]string, 0, len(k.tallies))
	for contestID := range k.tallies {
		contestIDs = append(contestIDs, contestID)
	}
	sort.Strings(contestIDs)

	precinctTallies := make([]types.BallotTally, 0)
	for _, contestID := range contestIDs {
		precinctIDs := make([]string, 0, len(k.tallies[contestID]))
		for precinctID := range k.tallies[contestID] {
			precinctIDs = append(precinctIDs, precinctID)
		}
		sort.Strings(precinctIDs)
		for _, precinctID := range precinctIDs {
			precinctTallies = append(precinctTallies, types.CopyBallotTally(k.tallies[contestID][precinctID]))
		}
	}

	summaryIDs := make([]string, 0, len(k.summaries))
	for contestID := range k.summaries {
		summaryIDs = append(summaryIDs, contestID)
	}
	sort.Strings(summaryIDs)

	summaries := make([]types.ContestTallySummary, 0, len(summaryIDs))
	for _, contestID := range summaryIDs {
		summaries = append(summaries, types.CopyContestSummary(*k.summaries[contestID]))
	}

	return types.State{
		PrecinctTallies: precinctTallies,
		Summaries:       summaries,
	}
}

// LoadState restores the keeper from snapshot state.
func (k *Keeper) LoadState(state types.State) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	k.tallies = make(map[string]map[string]types.BallotTally)
	k.summaries = make(map[string]*types.ContestTallySummary)

	for _, summary := range state.Summaries {
		if summary.ContestID == "" {
			return fmt.Errorf("summary missing contest id")
		}
		copySummary := types.CopyContestSummary(summary)
		copySummary.OptionTotals = make(map[string]uint64)
		copySummary.SubmittedPrecincts = 0
		k.summaries[summary.ContestID] = &copySummary
	}

	for _, tally := range state.PrecinctTallies {
		if err := types.ValidateBallotTally(tally); err != nil {
			return err
		}

		if _, ok := k.tallies[tally.ContestID]; !ok {
			k.tallies[tally.ContestID] = make(map[string]types.BallotTally)
		}
		if _, exists := k.tallies[tally.ContestID][tally.PrecinctID]; exists {
			return fmt.Errorf("duplicate precinct tally for contest %q precinct %q", tally.ContestID, tally.PrecinctID)
		}
		k.tallies[tally.ContestID][tally.PrecinctID] = types.CopyBallotTally(tally)

		summary, ok := k.summaries[tally.ContestID]
		if !ok {
			summary = &types.ContestTallySummary{
				ContestID:    tally.ContestID,
				OptionTotals: make(map[string]uint64),
			}
			k.summaries[tally.ContestID] = summary
		}
		if summary.OptionTotals == nil {
			summary.OptionTotals = make(map[string]uint64)
		}
		for option, count := range tally.OptionCounts {
			summary.OptionTotals[option] += count
		}
		summary.SubmittedPrecincts = uint64(len(k.tallies[tally.ContestID]))
	}

	return nil
}
