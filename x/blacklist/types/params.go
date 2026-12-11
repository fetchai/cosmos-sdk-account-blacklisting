package types

import (
	errorsmod "cosmossdk.io/errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

// DefaultParams returns the default module parameters: no admins. Without
// admins nobody can manage the blacklist.
func DefaultParams() Params {
	return Params{}
}

// Validate checks that all admin addresses are valid and unique.
func (p Params) Validate() error {
	_, err := ParseUniqueAddresses(p.Admins)
	return err
}

// ParseUniqueAddresses decodes the given bech32 addresses, rejecting invalid
// and duplicate ones. Duplicates are detected on the decoded address bytes.
func ParseUniqueAddresses(addrs []string) ([]sdk.AccAddress, error) {
	seen := make(map[string]struct{}, len(addrs))
	res := make([]sdk.AccAddress, 0, len(addrs))
	for _, a := range addrs {
		addr, err := sdk.AccAddressFromBech32(a)
		if err != nil {
			return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "%q: %s", a, err)
		}
		if _, ok := seen[string(addr)]; ok {
			return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "duplicate address %q", a)
		}
		seen[string(addr)] = struct{}{}
		res = append(res, addr)
	}
	return res, nil
}
