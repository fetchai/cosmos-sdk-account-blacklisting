package ante

import (
	"context"

	errorsmod "cosmossdk.io/errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
)

// BlacklistKeeper defines the blacklist keeper functionality the decorator
// needs.
type BlacklistKeeper interface {
	EnsureNotBlacklisted(ctx context.Context, addr sdk.AccAddress) error
}

// BlacklistDecorator rejects the transactions of blacklisted accounts. It
// must run before fee deduction, so that a rejected transaction costs nobody
// anything.
//
// A transaction is rejected if a blacklisted account
//   - signed it: the transaction signers are the signers of its messages,
//     plus the fee payer;
//   - is the fee granter, i.e. somebody else spends its fee allowance.
//
// The message handlers reject the messages signed by a blacklisted account
// as well, but only when they are executed, after the fee has been paid. They
// also cover what a transaction does not show: the messages somebody else
// executes for the account (see Keeper.MsgServer).
type BlacklistDecorator struct {
	keeper BlacklistKeeper
}

func NewBlacklistDecorator(keeper BlacklistKeeper) BlacklistDecorator {
	return BlacklistDecorator{keeper: keeper}
}

func (d BlacklistDecorator) AnteHandle(ctx sdk.Context, tx sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	sigTx, ok := tx.(authsigning.Tx)
	if !ok {
		return ctx, errorsmod.Wrap(sdkerrors.ErrTxDecode, "invalid transaction type")
	}
	// the signers of the messages and the fee payer
	addrs, err := sigTx.GetSigners()
	if err != nil {
		return ctx, err
	}
	if granter := sigTx.FeeGranter(); len(granter) != 0 {
		addrs = append(addrs, granter)
	}
	for _, addr := range addrs {
		if err := d.keeper.EnsureNotBlacklisted(ctx, addr); err != nil {
			return ctx, err
		}
	}
	return next(ctx, tx, simulate)
}
