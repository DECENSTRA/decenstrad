package types

import "fmt"

// AuditRecord represents a tamper-evident event emitted by a module.
type AuditRecord struct {
	ID          string
	Module      string
	ReferenceID string
	Action      string
	Actor       string
	Timestamp   uint64
	Hash        string
	Metadata    string
}

// State captures audit records for snapshotting.
type State struct {
	Records []AuditRecord `json:"records"`
}

// ValidateRecord enforces required fields on audit records.
func ValidateRecord(record AuditRecord) error {
	switch {
	case record.ID == "":
		return fmt.Errorf("audit id is required")
	case record.Module == "":
		return fmt.Errorf("module is required")
	case record.ReferenceID == "":
		return fmt.Errorf("reference id is required")
	case record.Action == "":
		return fmt.Errorf("action is required")
	case record.Actor == "":
		return fmt.Errorf("actor is required")
	default:
		return nil
	}
}
