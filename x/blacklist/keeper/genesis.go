package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/fetchai/cosmos-sdk-account-blacklisting/x/blacklist/types"
)

// InitGenesis initializes the module state from the genesis state.
func (k Keeper) InitGenesis(ctx context.Context, gs types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.SetParams(ctx, gs.Params); err != nil {
		return err
	}
	for _, a := range gs.BlacklistedAccounts {
		if err := k.Blacklist(ctx, sdk.MustAccAddressFromBech32(a)); err != nil {
			return err
		}
	}
	return nil
}

// ExportGenesis returns the module's genesis state.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	params, err := k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}
	var blacklisted []string
	err = k.BlacklistedAccounts.Walk(ctx, nil, func(addr []byte) (bool, error) {
		blacklisted = append(blacklisted, sdk.AccAddress(addr).String())
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	return &types.GenesisState{Params: params, BlacklistedAccounts: blacklisted}, nil
}
