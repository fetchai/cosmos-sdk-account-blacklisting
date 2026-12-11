package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrBlacklisted        = errorsmod.Register(ModuleName, 2, "account is blacklisted")
	ErrProtectedAddress   = errorsmod.Register(ModuleName, 3, "address is protected from blacklisting")
	ErrAlreadyBlacklisted = errorsmod.Register(ModuleName, 4, "account is already blacklisted")
	ErrNotBlacklisted     = errorsmod.Register(ModuleName, 5, "account is not blacklisted")
)
