package keeper

import (
	"sort"
	"sync"

	"github.com/DECENSTRA/decenstrad/x/audit/types"
)

// Keeper stores audit records keyed by module and reference.
type Keeper struct {
	mu      sync.RWMutex
	records map[string][]types.AuditRecord
}

// NewKeeper returns an empty audit keeper.
func NewKeeper() *Keeper {
	return &Keeper{
		records: make(map[string][]types.AuditRecord),
	}
}

// RecordAudit appends an audit record to the log.
func (k *Keeper) RecordAudit(record types.AuditRecord) (types.AuditRecord, error) {
	if err := types.ValidateRecord(record); err != nil {
		return types.AuditRecord{}, err
	}

	k.mu.Lock()
	defer k.mu.Unlock()

	key := k.key(record.Module, record.ReferenceID)
	k.records[key] = append(k.records[key], record)
	return record, nil
}

// QueryAuditTrail returns audit records for a module/reference pair.
func (k *Keeper) QueryAuditTrail(module, referenceID string, offset, limit uint64) []types.AuditRecord {
	k.mu.RLock()
	defer k.mu.RUnlock()

	records := k.records[k.key(module, referenceID)]
	if offset >= uint64(len(records)) {
		return nil
	}

	end := len(records)
	if limit > 0 {
		if o := int(offset) + int(limit); o < end {
			end = o
		}
	}

	out := make([]types.AuditRecord, end-int(offset))
	copy(out, records[offset:end])
	return out
}

// State returns a deterministic snapshot of stored audit records.
func (k *Keeper) State() types.State {
	k.mu.RLock()
	defer k.mu.RUnlock()

	keys := make([]string, 0, len(k.records))
	for key := range k.records {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	out := make([]types.AuditRecord, 0)
	for _, key := range keys {
		out = append(out, k.records[key]...)
	}
	return types.State{Records: out}
}

// LoadState replaces logs with the provided records.
func (k *Keeper) LoadState(state types.State) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	k.records = make(map[string][]types.AuditRecord)
	for _, record := range state.Records {
		if err := types.ValidateRecord(record); err != nil {
			return err
		}
		key := k.key(record.Module, record.ReferenceID)
		k.records[key] = append(k.records[key], record)
	}
	return nil
}

func (k *Keeper) key(module, referenceID string) string {
	return module + "|" + referenceID
}
