package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

	"github.com/fetchai/cosmos-sdk-account-blacklisting/x/blacklist/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns an implementation of the module's MsgServer.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return msgServer{Keeper: k}
}

var _ types.MsgServer = msgServer{}

func (s msgServer) BlacklistAccounts(ctx context.Context, msg *types.MsgBlacklistAccounts) (*types.MsgBlacklistAccountsResponse, error) {
	err := s.update(ctx, msg.Admin, msg.Addresses, s.Blacklist, types.EventTypeBlacklistAccount)
	return &types.MsgBlacklistAccountsResponse{}, err
}

func (s msgServer) UnblacklistAccounts(ctx context.Context, msg *types.MsgUnblacklistAccounts) (*types.MsgUnblacklistAccountsResponse, error) {
	err := s.update(ctx, msg.Admin, msg.Addresses, s.Unblacklist, types.EventTypeUnblacklistAccount)
	return &types.MsgUnblacklistAccountsResponse{}, err
}

// update applies a blacklist change requested by admin to the accounts at
// addresses: it checks that admin is a module admin, applies the change to
// every account and emits an event for each of them.
//
// The change is applied to all accounts or to none: it is made on a branch of
// the state that is only written back if no account failed.
func (s msgServer) update(
	ctx context.Context,
	admin string,
	addresses []string,
	change func(context.Context, sdk.AccAddress) error,
	eventType string,
) error {
	adminAddr, err := sdk.AccAddressFromBech32(admin)
	if err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid admin address: %s", err)
	}
	isAdmin, err := s.IsAdmin(ctx, adminAddr)
	if err != nil {
		return err
	}
	if !isAdmin {
		return errorsmod.Wrapf(sdkerrors.ErrUnauthorized, "%s is not a blacklist admin", admin)
	}
	if len(addresses) == 0 {
		return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "no addresses")
	}
	addrs, err := types.ParseUniqueAddresses(addresses)
	if err != nil {
		return err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	cacheCtx, write := sdkCtx.CacheContext()
	for _, addr := range addrs {
		if err := change(cacheCtx, addr); err != nil {
			return err
		}
	}
	write()

	for _, addr := range addrs {
		sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
			eventType,
			sdk.NewAttribute(types.AttributeKeyAddress, addr.String()),
			sdk.NewAttribute(types.AttributeKeyAdmin, admin),
		))
	}
	return nil
}
