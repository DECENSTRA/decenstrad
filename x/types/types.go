package types

import "fmt"

// Precinct holds metadata for a registered polling location.
type Precinct struct {
	ID           string
	Name         string
	Jurisdiction string
	Registrar    string
	PublicKey    string
}

// State captures registry entries for snapshotting.
type State struct {
	Precincts []Precinct `json:"precincts"`
}

// ValidatePrecinct performs stateless validation on the precinct definition.
func ValidatePrecinct(precinct Precinct) error {
	switch {
	case precinct.ID == "":
		return fmt.Errorf("precinct id is required")
	case precinct.Name == "":
		return fmt.Errorf("precinct name is required")
	case precinct.Jurisdiction == "":
		return fmt.Errorf("precinct jurisdiction is required")
	case precinct.Registrar == "":
		return fmt.Errorf("precinct registrar is required")
	case precinct.PublicKey == "":
		return fmt.Errorf("precinct public key is required")
	default:
		return nil
	}
}
