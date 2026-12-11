package keeper

import (
	"context"

	"google.golang.org/grpc"

	errorsmod "cosmossdk.io/errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	gogogrpc "github.com/cosmos/gogoproto/grpc"
)

var _ banktypes.SendRestrictionFn = Keeper{}.SendRestriction

// SendRestriction is a bank send restriction that rejects transfers
// originating from a blacklisted account, whoever initiates them. Incoming
// transfers are unaffected.
//
// The message handlers already reject the messages signed by a blacklisted
// account (see MsgServer). This additionally covers the transfers that are
// not the execution of such a message.
func (k Keeper) SendRestriction(ctx context.Context, fromAddr, toAddr sdk.AccAddress, _ sdk.Coins) (sdk.AccAddress, error) {
	return toAddr, k.EnsureNotBlacklisted(ctx, fromAddr)
}

// MsgServer wraps the app's Msg service registrar so that every message
// handler first rejects messages signed by a blacklisted account.
//
// All message execution goes through these handlers: the messages of a
// transaction, and the messages nested in or dispatched by authz, gov, group,
// Interchain Accounts and CosmWasm contracts. The signer of a message is the
// account it acts for, whoever triggered it: for a message executed through
// an authz grant, that is the granter. The check runs when the message is
// executed, so it observes blacklist changes made earlier in the same
// transaction.
func (k Keeper) MsgServer(server gogogrpc.Server) gogogrpc.Server {
	return msgServerWrapper{Server: server, k: k}
}

type msgServerWrapper struct {
	gogogrpc.Server
	k Keeper
}

func (w msgServerWrapper) RegisterService(sd *grpc.ServiceDesc, handler interface{}) {
	wrapped := *sd
	wrapped.Methods = make([]grpc.MethodDesc, len(sd.Methods))
	for i, method := range sd.Methods {
		wrapped.Methods[i] = grpc.MethodDesc{
			MethodName: method.MethodName,
			Handler:    w.k.wrapMsgHandler(method.Handler),
		}
	}
	w.Server.RegisterService(&wrapped, handler)
}

// wrapMsgHandler makes a generated Msg method handler check the message
// signers before calling into the Msg server.
//
// The check runs inside the interceptor chain, on the request the Msg server
// would receive. This is required because baseapp invokes these handlers in
// three ways:
//   - to execute a message: with a no-op decoder and an interceptor that
//     substitutes the actual message;
//   - through hybrid handlers: with a decoder that fills in the message and a
//     nil interceptor;
//   - at startup, to discover the request type: with an interceptor that
//     never calls the handler, hence the check never runs.
func (k Keeper) wrapMsgHandler(next grpc.MethodHandler) grpc.MethodHandler {
	return func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
		return next(srv, ctx, dec, func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
			checked := func(ctx context.Context, req interface{}) (interface{}, error) {
				if err := k.ensureMsgSignersNotBlacklisted(ctx, req); err != nil {
					return nil, err
				}
				return handler(ctx, req)
			}
			if interceptor == nil {
				return checked(ctx, req)
			}
			return interceptor(ctx, req, info, checked)
		})
	}
}

func (k Keeper) ensureMsgSignersNotBlacklisted(ctx context.Context, req interface{}) error {
	msg, ok := req.(sdk.Msg)
	if !ok {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidType, "%T is not a message", req)
	}
	signers, _, err := k.cdc.GetMsgV1Signers(msg)
	if err != nil {
		return err
	}
	for _, signer := range signers {
		if err := k.EnsureNotBlacklisted(ctx, signer); err != nil {
			return err
		}
	}
	return nil
}
