# cosmos-sdk-account-blacklisting

A Cosmos SDK module (`x/blacklist`) that keeps a list of blacklisted accounts.
A blacklisted account cannot sign transactions, have messages executed on its
behalf, or have funds leave it. It can still receive funds.

## Messages and queries

| | |
|---|---|
| `MsgBlacklistAccounts` | adds a list of accounts to the blacklist |
| `MsgUnblacklistAccounts` | removes a list of accounts from the blacklist |
| `Query/Account` | whether an account is blacklisted |
| `Query/Accounts` | all blacklisted accounts |
| `Query/Admins` | the admins |

Both messages can be sent only by an admin, and fail as a whole if any of the
listed addresses cannot be processed. Module accounts, admins and the addresses
the app declares protected cannot be blacklisted.

There is no message that changes the admins. They are set in the genesis state
(or by the upgrade handler that adds the module) and can be changed only by an
upgrade handler calling `Keeper.SetAdmins`. The module has no parameters.

## Wiring the module into an app

The blacklist is enforced in three places, and the app has to wire up all of
them:

```go
import (
	"github.com/fetchai/cosmos-sdk-account-blacklisting/x/blacklist"
	blacklistante "github.com/fetchai/cosmos-sdk-account-blacklisting/x/blacklist/ante"
	blacklistkeeper "github.com/fetchai/cosmos-sdk-account-blacklisting/x/blacklist/keeper"
	blacklisttypes "github.com/fetchai/cosmos-sdk-account-blacklisting/x/blacklist/types"
)

app.BlacklistKeeper = blacklistkeeper.NewKeeper(
	appCodec,
	runtime.NewKVStoreService(keys[blacklisttypes.StoreKey]),
	app.AccountKeeper,
	app.ModuleAccountAddrs(), // addresses that can never be blacklisted
	isProtectedAddress,       // further protected addresses, may be nil
)

// 1. Bank transfers from a blacklisted account are rejected.
app.BankKeeper.AppendSendRestriction(app.BlacklistKeeper.SendRestriction)

// 2. Every message handler rejects messages signed by a blacklisted account,
//    also when the message is nested or dispatched by a contract.
cfg := module.NewConfigurator(appCodec, app.BlacklistKeeper.MsgServer(app.MsgServiceRouter()), app.GRPCQueryRouter())

// 3. Transactions signed by, or paid for by, a blacklisted account are
//    rejected. The decorator must run before the fee is deducted.
blacklistante.NewBlacklistDecorator(app.BlacklistKeeper)
```

The module itself is registered like any other one: `blacklist.NewAppModule(appCodec, app.BlacklistKeeper)`
in the module manager, and `blacklisttypes.ModuleName` in the genesis order.

## Development

```bash
go test ./...
```

```bash
./scripts/protocgen.sh
```
