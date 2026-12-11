package types_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/fetchai/cosmos-sdk-account-blacklisting/x/blacklist/types"
)

func TestGenesisStateValidate(t *testing.T) {
	addr1 := sdk.AccAddress("address1____________").String()
	addr2 := sdk.AccAddress("address2____________").String()

	require.NoError(t, types.DefaultGenesisState().Validate())
	require.NoError(t, types.DefaultParams().Validate())

	for name, tc := range map[string]struct {
		admins, blacklisted []string
		expErr              string
	}{
		"valid":             {admins: []string{addr1}, blacklisted: []string{addr2}},
		"no admins":         {blacklisted: []string{addr1, addr2}},
		"invalid admin":     {admins: []string{"invalid"}, expErr: "invalid admins: \"invalid\""},
		"empty admin":       {admins: []string{""}, expErr: "invalid admins: \"\""},
		"duplicate admin":   {admins: []string{addr1, addr2, addr1}, expErr: "invalid admins: duplicate address"},
		"invalid account":   {blacklisted: []string{"invalid"}, expErr: "invalid blacklisted accounts: \"invalid\""},
		"duplicate account": {blacklisted: []string{addr1, addr1}, expErr: "invalid blacklisted accounts: duplicate address"},
		"admin blacklisted": {admins: []string{addr1}, blacklisted: []string{addr2, addr1}, expErr: "invalid blacklisted accounts: admin"},
	} {
		t.Run(name, func(t *testing.T) {
			gs := types.GenesisState{Params: types.Params{Admins: tc.admins}, BlacklistedAccounts: tc.blacklisted}
			err := gs.Validate()
			if tc.expErr == "" {
				require.NoError(t, err)
				require.NoError(t, gs.Params.Validate())
			} else {
				require.ErrorContains(t, err, tc.expErr)
			}
		})
	}
}
