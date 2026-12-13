package types

import "fmt"

// DefaultGenesisState returns the default genesis state: no admins and an
// empty blacklist. Without admins nobody can manage the blacklist.
func DefaultGenesisState() *GenesisState {
	return &GenesisState{}
}

// Validate performs the stateless validation of the genesis state.
func (gs GenesisState) Validate() error {
	admins, err := ParseUniqueAddresses(gs.Admins)
	if err != nil {
		return fmt.Errorf("invalid admins: %w", err)
	}
	blacklisted, err := ParseUniqueAddresses(gs.BlacklistedAccounts)
	if err != nil {
		return fmt.Errorf("invalid blacklisted accounts: %w", err)
	}
	for _, admin := range admins {
		for _, addr := range blacklisted {
			if admin.Equals(addr) {
				return fmt.Errorf("invalid blacklisted accounts: admin %s is blacklisted", admin)
			}
		}
	}
	return nil
}
