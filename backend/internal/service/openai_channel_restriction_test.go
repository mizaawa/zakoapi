//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenAISelectAccountForModelWithExclusions_ChannelMappedRestrictionRejectsEarly(t *testing.T) {
	t.Parallel()

	channelSvc := newTestChannelService(makeStandardRepo(Channel{
		ID:                 1,
		Status:             StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: BillingModelSourceChannelMapped,
		ModelPricing: []ChannelModelPricing{
			{Platform: PlatformOpenAI, Models: []string{"gpt-4o"}},
		},
		ModelMapping: map[string]map[string]string{
			PlatformOpenAI: {"gpt-4.1": "o3-mini"},
		},
	}, map[int64]string{10: PlatformOpenAI}))

	svc := &OpenAIGatewayService{
		accountRepo: stubOpenAIAccountRepo{accounts: []Account{
			{ID: 1, Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
		}},
		channelService: channelSvc,
	}

	groupID := int64(10)
	_, err := svc.SelectAccountForModelWithExclusions(context.Background(), &groupID, "", "gpt-4.1", nil)
	require.ErrorIs(t, err, ErrNoAvailableAccounts)
	require.Contains(t, err.Error(), "channel pricing restriction")
}

func TestOpenAISelectAccountForModelWithExclusions_UpstreamRestrictionSkipsDisallowedAccount(t *testing.T) {
	t.Parallel()

	channelSvc := newTestChannelService(makeStandardRepo(Channel{
		ID:                 1,
		Status:             StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: BillingModelSourceUpstream,
		ModelPricing: []ChannelModelPricing{
			{Platform: PlatformOpenAI, Models: []string{"o3-mini"}},
		},
	}, map[int64]string{10: PlatformOpenAI}))

	svc := &OpenAIGatewayService{
		accountRepo: stubOpenAIAccountRepo{accounts: []Account{
			{
				ID:          1,
				Platform:    PlatformOpenAI,
				Status:      StatusActive,
				Schedulable: true,
				Priority:    10,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"gpt-4.1": "gpt-4o"},
				},
			},
			{
				ID:          2,
				Platform:    PlatformOpenAI,
				Status:      StatusActive,
				Schedulable: true,
				Priority:    20,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"gpt-4.1": "o3-mini"},
				},
			},
		}},
		channelService: channelSvc,
	}

	groupID := int64(10)
	account, err := svc.SelectAccountForModelWithExclusions(context.Background(), &groupID, "", "gpt-4.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(2), account.ID)
}

func TestOpenAISelectAccountForModelWithExclusions_StickyRestrictedUpstreamFallsBack(t *testing.T) {
	t.Parallel()

	channelSvc := newTestChannelService(makeStandardRepo(Channel{
		ID:                 1,
		Status:             StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: BillingModelSourceUpstream,
		ModelPricing: []ChannelModelPricing{
			{Platform: PlatformOpenAI, Models: []string{"o3-mini"}},
		},
	}, map[int64]string{10: PlatformOpenAI}))

	cache := &stubGatewayCache{
		sessionBindings: map[string]int64{"openai:sticky-session": 1},
	}
	svc := &OpenAIGatewayService{
		accountRepo: stubOpenAIAccountRepo{accounts: []Account{
			{
				ID:          1,
				Platform:    PlatformOpenAI,
				Status:      StatusActive,
				Schedulable: true,
				Priority:    10,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"gpt-4.1": "gpt-4o"},
				},
			},
			{
				ID:          2,
				Platform:    PlatformOpenAI,
				Status:      StatusActive,
				Schedulable: true,
				Priority:    20,
				Credentials: map[string]any{
					"model_mapping": map[string]any{"gpt-4.1": "o3-mini"},
				},
			},
		}},
		channelService: channelSvc,
		cache:          cache,
	}

	groupID := int64(10)
	account, err := svc.SelectAccountForModelWithExclusions(context.Background(), &groupID, "sticky-session", "gpt-4.1", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(2), account.ID)
	require.Equal(t, 1, cache.deletedSessions["openai:sticky-session"])
	require.Equal(t, int64(2), cache.sessionBindings["openai:sticky-session"])
}

func TestCustomSelectionEnforcesChannelPricingRestriction(t *testing.T) {
	t.Parallel()

	channelSvc := newTestChannelService(makeStandardRepo(Channel{
		ID:                 1,
		Status:             StatusActive,
		GroupIDs:           []int64{10},
		RestrictModels:     true,
		BillingModelSource: BillingModelSourceChannelMapped,
		ModelPricing: []ChannelModelPricing{
			{Platform: PlatformCustom, Models: []string{"upstream-model"}},
		},
	}, map[int64]string{10: PlatformComposite}))

	account := Account{
		ID:          1,
		Platform:    PlatformCustom,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Schedulable: true,
		GroupIDs:    []int64{10},
		Concurrency: 1,
		Credentials: map[string]any{
			"api_key":       "sk-custom",
			"base_url":      "https://custom.example.test",
			"model_mapping": map[string]any{"client-alias": "upstream-model"},
		},
	}
	svc := &OpenAIGatewayService{
		accountRepo:    stubOpenAIAccountRepo{accounts: []Account{account}},
		channelService: channelSvc,
	}
	groupID := int64(10)
	ctx := context.Background()
	require.True(t, svc.checkChannelPricingRestriction(ctx, &groupID, "client-alias"))
	require.True(t, svc.checkChannelPricingRestrictionForPlatform(ctx, &groupID, PlatformComposite, "client-alias"))
	selected, err := svc.selectAccountForModelWithExclusions(
		ctx, &groupID, PlatformCustom, "", "client-alias", nil, false, 0, "", false,
	)
	require.ErrorIs(t, err, ErrNoAvailableAccounts)
	require.Nil(t, selected)
	// A priced upstream name is not an allowed input to the account.
	selected, err = svc.selectAccountForModelWithExclusions(
		ctx, &groupID, PlatformCustom, "", "upstream-model", nil, false, 0, "", false,
	)
	require.ErrorIs(t, err, ErrNoAvailableAccounts)
	require.Nil(t, selected)
}

func TestOpenAIWSTurnRequiresBothAccountAndChannel(t *testing.T) {
	gid := int64(10)
	svc := &OpenAIGatewayService{channelService: newTestChannelService(makeStandardRepo(Channel{
		ID: 1, Status: StatusActive, GroupIDs: []int64{gid}, RestrictModels: true,
		BillingModelSource: BillingModelSourceRequested,
		ModelPricing:       []ChannelModelPricing{{Platform: PlatformOpenAI, Models: []string{"allowed", "channel-only"}}},
	}, map[int64]string{gid: PlatformOpenAI}))}
	account := &Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"model_mapping": map[string]any{"allowed": "target", "account-only": "target"}}}
	mapping := ChannelMappingResult{Mapped: true, MappedModel: "target"}
	require.True(t, svc.AllowsOpenAIWSTurn(t.Context(), &gid, account, "allowed", mapping))
	require.False(t, svc.AllowsOpenAIWSTurn(t.Context(), &gid, account, "account-only", mapping))
	require.False(t, svc.AllowsOpenAIWSTurn(t.Context(), &gid, account, "channel-only", mapping))
}

func TestCustomAllowlistChannelPricingSources(t *testing.T) {
	groupID := int64(10)
	account := customMappingSchedulerAccount(1, map[string]any{"route": "target"})
	account.GroupIDs = []int64{groupID}
	for _, tc := range []struct {
		source, priced string
		allowed        bool
	}{
		{BillingModelSourceRequested, "public", true}, {BillingModelSourceRequested, "route", false},
		{BillingModelSourceChannelMapped, "route", true}, {BillingModelSourceChannelMapped, "target", false},
		{BillingModelSourceUpstream, "target", true}, {BillingModelSourceUpstream, "public", false},
	} {
		t.Run(tc.source+"/"+tc.priced, func(t *testing.T) {
			channel := newTestChannelService(makeStandardRepo(Channel{ID: 1, Status: StatusActive, GroupIDs: []int64{groupID}, RestrictModels: true, BillingModelSource: tc.source,
				ModelMapping: map[string]map[string]string{PlatformCustom: {"public": "route"}},
				ModelPricing: []ChannelModelPricing{{Platform: PlatformCustom, Models: []string{tc.priced}}},
			}, map[int64]string{groupID: PlatformComposite}))
			svc := &OpenAIGatewayService{accountRepo: stubOpenAIAccountRepo{accounts: []Account{*account}}, channelService: channel}
			ctx := WithRequestedPublicModel(t.Context(), "public")
			picked, err := svc.selectAccountForModelWithExclusions(ctx, &groupID, PlatformCustom, "", "route", nil, false, 0, "", false)
			if tc.allowed {
				require.NoError(t, err)
				require.NotNil(t, picked)
			} else {
				require.ErrorIs(t, err, ErrNoAvailableAccounts)
				require.Nil(t, picked)
			}
			list := channel.ModelListRestriction(ctx, &groupID, nil, func() []Account { return []Account{*account} })
			require.Equal(t, tc.allowed, list.Allows("public"))
		})
	}
}
