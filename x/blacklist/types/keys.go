package types

import "cosmossdk.io/collections"

const (
	// ModuleName defines the module name.
	ModuleName = "blacklist"

	// StoreKey defines the primary module store key.
	StoreKey = ModuleName
)

var (
	// AdminsKey is the store prefix of the set of admins: the only addresses
	// allowed to manage the blacklist.
	AdminsKey = collections.NewPrefix(0)

	// BlacklistedAccountsKey is the store prefix of the blacklist: the set
	// of blacklisted accounts.
	BlacklistedAccountsKey = collections.NewPrefix(1)
)
