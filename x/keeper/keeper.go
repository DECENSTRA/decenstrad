package keeper

import (
	"fmt"
	"sort"
	"sync"

	"github.com/DECENSTRA/decenstrad/x/precinct/types"
)

// Keeper manages precinct registry state in-memory.
type Keeper struct {
	mu        sync.RWMutex
	precincts map[string]types.Precinct
}

// NewKeeper returns an empty precinct keeper.
func NewKeeper() *Keeper {
	return &Keeper{
		precincts: make(map[string]types.Precinct),
	}
}

// RegisterPrecinct enrolls a precinct and returns the stored record.
func (k *Keeper) RegisterPrecinct(precinct types.Precinct) (types.Precinct, error) {
	if err := types.ValidatePrecinct(precinct); err != nil {
		return types.Precinct{}, err
	}

	k.mu.Lock()
	defer k.mu.Unlock()

	if _, exists := k.precincts[precinct.ID]; exists {
		return types.Precinct{}, errDuplicatePrecinct(precinct.ID)
	}

	k.precincts[precinct.ID] = precinct
	return precinct, nil
}

// GetPrecinct returns a precinct by ID.
func (k *Keeper) GetPrecinct(id string) (types.Precinct, bool) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	precinct, ok := k.precincts[id]
	return precinct, ok
}

// ListPrecincts returns all registered precincts sorted by ID.
func (k *Keeper) ListPrecincts() []types.Precinct {
	k.mu.RLock()
	defer k.mu.RUnlock()

	ids := make([]string, 0, len(k.precincts))
	for id := range k.precincts {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	out := make([]types.Precinct, 0, len(ids))
	for _, id := range ids {
		out = append(out, k.precincts[id])
	}
	return out
}

// State returns a deterministic snapshot of the registry.
func (k *Keeper) State() types.State {
	k.mu.RLock()
	defer k.mu.RUnlock()

	ids := make([]string, 0, len(k.precincts))
	for id := range k.precincts {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	out := make([]types.Precinct, 0, len(ids))
	for _, id := range ids {
		out = append(out, k.precincts[id])
	}
	return types.State{Precincts: out}
}

// LoadState replaces the registry with the provided entries.
func (k *Keeper) LoadState(state types.State) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	k.precincts = make(map[string]types.Precinct, len(state.Precincts))
	for _, precinct := range state.Precincts {
		if err := types.ValidatePrecinct(precinct); err != nil {
			return err
		}
		if _, exists := k.precincts[precinct.ID]; exists {
			return errDuplicatePrecinct(precinct.ID)
		}
		k.precincts[precinct.ID] = precinct
	}
	return nil
}

func errDuplicatePrecinct(id string) error {
	return fmt.Errorf("duplicate precinct id %q", id)
}
