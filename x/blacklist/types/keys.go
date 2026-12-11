package types

import "cosmossdk.io/collections"

const (
	// ModuleName defines the module name.
	ModuleName = "blacklist"

	// StoreKey defines the primary module store key.
	StoreKey = ModuleName
)

var (
	// ParamsKey is the store key of the module parameters.
	ParamsKey = collections.NewPrefix(0)

	// BlacklistedAccountsKey is the store prefix of the blacklist: the set
	// of blacklisted accounts.
	BlacklistedAccountsKey = collections.NewPrefix(1)
)
