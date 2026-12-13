package keeper

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"cosmossdk.io/collections"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/fetchai/cosmos-sdk-account-blacklisting/x/blacklist/types"
)

type queryServer struct {
	k Keeper
}

// NewQueryServerImpl returns an implementation of the module's QueryServer.
func NewQueryServerImpl(k Keeper) types.QueryServer {
	return queryServer{k: k}
}

var _ types.QueryServer = queryServer{}

func (q queryServer) Admins(ctx context.Context, req *types.QueryAdminsRequest) (*types.QueryAdminsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "empty request")
	}
	admins, pageRes, err := query.CollectionPaginate(ctx, q.k.Admins, req.Pagination,
		func(addr []byte, _ collections.NoValue) (string, error) {
			return sdk.AccAddress(addr).String(), nil
		},
	)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &types.QueryAdminsResponse{Admins: admins, Pagination: pageRes}, nil
}

func (q queryServer) Account(ctx context.Context, req *types.QueryAccountRequest) (*types.QueryAccountResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "empty request")
	}
	addr, err := sdk.AccAddressFromBech32(req.Address)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid address: %s", err)
	}
	blacklisted, err := q.k.IsBlacklisted(ctx, addr)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &types.QueryAccountResponse{Blacklisted: blacklisted}, nil
}

func (q queryServer) Accounts(ctx context.Context, req *types.QueryAccountsRequest) (*types.QueryAccountsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "empty request")
	}
	addrs, pageRes, err := query.CollectionPaginate(ctx, q.k.BlacklistedAccounts, req.Pagination,
		func(addr []byte, _ collections.NoValue) (string, error) {
			return sdk.AccAddress(addr).String(), nil
		},
	)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &types.QueryAccountsResponse{Addresses: addrs, Pagination: pageRes}, nil
}
