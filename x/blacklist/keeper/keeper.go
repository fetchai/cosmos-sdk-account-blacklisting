package keeper

import (
	"context"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/store"
	errorsmod "cosmossdk.io/errors"

	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/fetchai/cosmos-sdk-account-blacklisting/x/blacklist/types"
)

// ProtectedAddressFn reports whether an address is controlled by the protocol
// and must therefore never be blacklisted.
type ProtectedAddressFn func(ctx context.Context, addr sdk.AccAddress) bool

// Keeper manages the blacklist module state: the blacklist and its admins.
//
// A blacklisted account is blocked in three places:
//   - the ante handler (see the ante package) rejects the transactions it
//     signed, or that would spend its fee allowance, before any fee is paid;
//   - the message handlers reject every message signed by it, whoever
//     executes the message: a transaction, an authz grantee, a contract, ...
//     (see MsgServer);
//   - the bank module rejects every transfer of funds from it (see
//     SendRestriction).
//
// It still receives funds.
type Keeper struct {
	cdc           codec.Codec
	accountKeeper types.AccountKeeper

	// moduleAddrs are the addresses of the app's module accounts.
	moduleAddrs map[string]bool
	// isProtected identifies further protocol-controlled addresses. Optional.
	isProtected ProtectedAddressFn

	Schema              collections.Schema
	Admins              collections.KeySet[[]byte]
	BlacklistedAccounts collections.KeySet[[]byte]
}

// NewKeeper creates a new blacklist Keeper. moduleAddrs holds the bech32
// addresses of the app's module accounts; isProtected may be nil.
func NewKeeper(
	cdc codec.Codec,
	storeService store.KVStoreService,
	accountKeeper types.AccountKeeper,
	moduleAddrs map[string]bool,
	isProtected ProtectedAddressFn,
) Keeper {
	sb := collections.NewSchemaBuilder(storeService)
	k := Keeper{
		cdc:                 cdc,
		accountKeeper:       accountKeeper,
		moduleAddrs:         moduleAddrs,
		isProtected:         isProtected,
		Admins:              collections.NewKeySet(sb, types.AdminsKey, "admins", collections.BytesKey),
		BlacklistedAccounts: collections.NewKeySet(sb, types.BlacklistedAccountsKey, "blacklisted_accounts", collections.BytesKey),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema
	return k
}

// IsBlacklisted reports whether the account is blacklisted.
func (k Keeper) IsBlacklisted(ctx context.Context, addr sdk.AccAddress) (bool, error) {
	return k.BlacklistedAccounts.Has(ctx, addr)
}

// EnsureNotBlacklisted returns ErrBlacklisted if the account is blacklisted.
func (k Keeper) EnsureNotBlacklisted(ctx context.Context, addr sdk.AccAddress) error {
	blacklisted, err := k.IsBlacklisted(ctx, addr)
	if err != nil {
		return err
	}
	if blacklisted {
		return types.ErrBlacklisted.Wrap(addr.String())
	}
	return nil
}

// Blacklist adds the account to the blacklist. No account needs to exist at
// the address. Protected addresses are rejected.
func (k Keeper) Blacklist(ctx context.Context, addr sdk.AccAddress) error {
	if err := k.ensureNotProtected(ctx, addr); err != nil {
		return err
	}
	blacklisted, err := k.IsBlacklisted(ctx, addr)
	if err != nil {
		return err
	}
	if blacklisted {
		return types.ErrAlreadyBlacklisted.Wrap(addr.String())
	}
	return k.BlacklistedAccounts.Set(ctx, addr)
}

// Unblacklist removes the account from the blacklist.
func (k Keeper) Unblacklist(ctx context.Context, addr sdk.AccAddress) error {
	blacklisted, err := k.IsBlacklisted(ctx, addr)
	if err != nil {
		return err
	}
	if !blacklisted {
		return types.ErrNotBlacklisted.Wrap(addr.String())
	}
	return k.BlacklistedAccounts.Remove(ctx, addr)
}

// SetAdmins replaces the admins with the given addresses, which must be valid
// and unique. A blacklisted account cannot be made an admin: admins are
// protected from blacklisting, so the admins and the blacklist must stay
// disjoint.
//
// There is deliberately no message for this: the admins are set at genesis,
// or by the upgrade handler that adds the module, and are changed by upgrade
// handlers only. Without admins nobody can manage the blacklist.
func (k Keeper) SetAdmins(ctx context.Context, admins []string) error {
	addrs, err := types.ParseUniqueAddresses(admins)
	if err != nil {
		return errorsmod.Wrap(err, "admin")
	}
	for _, addr := range addrs {
		if err := k.EnsureNotBlacklisted(ctx, addr); err != nil {
			return errorsmod.Wrap(err, "admin")
		}
	}
	if err := k.Admins.Clear(ctx, nil); err != nil {
		return err
	}
	for _, addr := range addrs {
		if err := k.Admins.Set(ctx, addr); err != nil {
			return err
		}
	}
	return nil
}

// GetAdmins returns the addresses of the admins.
func (k Keeper) GetAdmins(ctx context.Context) ([]string, error) {
	var admins []string
	err := k.Admins.Walk(ctx, nil, func(addr []byte) (bool, error) {
		admins = append(admins, sdk.AccAddress(addr).String())
		return false, nil
	})
	return admins, err
}

// IsAdmin reports whether the address is one of the admins.
func (k Keeper) IsAdmin(ctx context.Context, addr sdk.AccAddress) (bool, error) {
	return k.Admins.Has(ctx, addr)
}

// ensureNotProtected returns ErrProtectedAddress for addresses that must
// never be on the blacklist: blacklisting them could lock the module out of
// its own administration or break automatic protocol operations.
func (k Keeper) ensureNotProtected(ctx context.Context, addr sdk.AccAddress) error {
	if k.moduleAddrs[addr.String()] {
		return types.ErrProtectedAddress.Wrapf("%s is a module account", addr)
	}
	if _, ok := k.accountKeeper.GetAccount(ctx, addr).(sdk.ModuleAccountI); ok {
		return types.ErrProtectedAddress.Wrapf("%s is a module account", addr)
	}
	if k.isProtected != nil && k.isProtected(ctx, addr) {
		return types.ErrProtectedAddress.Wrapf("%s is a protocol-controlled address", addr)
	}
	admin, err := k.IsAdmin(ctx, addr)
	if err != nil {
		return err
	}
	if admin {
		return types.ErrProtectedAddress.Wrapf("%s is a blacklist admin", addr)
	}
	return nil
}
