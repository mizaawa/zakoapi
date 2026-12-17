package service

import (
	"context"
	"log/slog"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

// ModelListRestriction applies a channel's restrict_models switch to model
// catalogues fetched with an API key: only models a request could be admitted
// with (the channel prices them) are listed, matching the model plaza.
//
// A nil *ModelListRestriction means the group's channel does not restrict
// models and every catalogue entry is kept. Values are built per request and
// are not safe for concurrent use.
type ModelListRestriction struct {
	lk      *channelLookup
	groupID int64
	// upstream: billing_model_source=upstream skips the request precheck and
	// requires an account whose mapped upstream model is priced.
	upstream bool
	// Custom requests enter account selection after channel mapping.
	custom      bool
	loadAccount func() []Account
	accounts    []Account
	loaded      bool
	memo        map[string]bool
}

// ModelListRestriction returns nil when the group has no active channel with
// restrict_models enabled. A channel cache failure keeps the catalogue
// unfiltered. Group-specific price overrides do not extend a restricted channel.
func (s *ChannelService) ModelListRestriction(ctx context.Context, groupID *int64, _ *Group, accounts func() []Account) *ModelListRestriction {
	if s == nil || groupID == nil {
		return nil
	}
	lk, err := s.lookupGroupChannel(ctx, *groupID)
	if err != nil {
		slog.Warn("failed to load channel cache for model list restriction", "group_id", *groupID, "error", err)
		return nil
	}
	if lk == nil || !lk.channel.RestrictModels {
		return nil
	}
	return &ModelListRestriction{
		lk:          lk,
		groupID:     *groupID,
		upstream:    lk.channel.BillingModelSource == BillingModelSourceUpstream,
		custom:      lk.platform == PlatformCustom || lk.platform == PlatformComposite,
		loadAccount: accounts,
		memo:        make(map[string]bool),
	}
}

// ModelListRestriction builds the restriction for a model list served by this
// gateway. group (the API key's group) is optional.
func (s *GatewayService) ModelListRestriction(ctx context.Context, groupID *int64, group *Group) *ModelListRestriction {
	if s == nil {
		return nil
	}
	return s.channelService.ModelListRestriction(ctx, groupID, group, func() []Account {
		return listRestrictionAccounts(ctx, s.accountRepo, s.cfg, groupID)
	})
}

// ModelListRestriction builds the restriction for a model list served by this
// gateway. group (the API key's group) is optional.
func (s *OpenAIGatewayService) ModelListRestriction(ctx context.Context, groupID *int64, group *Group) *ModelListRestriction {
	if s == nil {
		return nil
	}
	return s.channelService.ModelListRestriction(ctx, groupID, group, func() []Account {
		return listRestrictionAccounts(ctx, s.accountRepo, s.cfg, groupID)
	})
}

// listRestrictionAccounts lists the accounts a request from the group could be
// scheduled on: simple mode schedules across all accounts, otherwise the group's.
func listRestrictionAccounts(ctx context.Context, repo AccountRepository, cfg *config.Config, groupID *int64) []Account {
	if repo == nil || groupID == nil {
		return nil
	}
	var accounts []Account
	var err error
	if cfg != nil && cfg.RunMode == config.RunModeSimple {
		accounts, err = repo.ListSchedulable(ctx)
	} else {
		accounts, err = repo.ListSchedulableByGroupID(ctx, *groupID)
	}
	if err != nil {
		slog.Warn("failed to list accounts for model list restriction", "group_id", *groupID, "error", err)
		return nil
	}
	return accounts
}

// Active reports whether entries are filtered at all.
func (r *ModelListRestriction) Active() bool {
	return r != nil
}

// Allows reports whether a concrete client-facing model ID may be listed.
// Patterns are never listed while the restriction is active.
func (r *ModelListRestriction) Allows(model string) bool {
	if r == nil {
		return true
	}
	model = strings.TrimSpace(model)
	if model == "" || strings.HasSuffix(model, wildcardSuffix) {
		return false
	}
	if allowed, ok := r.memo[model]; ok {
		return allowed
	}
	allowed := r.allows(model)
	r.memo[model] = allowed
	return allowed
}

func (r *ModelListRestriction) allows(model string) bool {
	mapping := resolveMapping(r.lk, r.groupID, model)
	if !r.upstream {
		billing := billingModelForRestriction(r.lk.channel.BillingModelSource, model, mapping.MappedModel)
		if checkRestricted(r.lk, r.groupID, billing) {
			return false
		}
		if !r.custom || r.loadAccount == nil {
			return true
		}
	}
	// Pricing and permission must hold on the same candidate. In particular,
	// a priced target is not an additional input alias for a mapped account.
	if r.custom {
		model = mapping.MappedModel
	}
	accounts := r.accountList()
	for i := range accounts {
		account := &accounts[i]
		if !r.accountServesPlatform(account) || !r.accountSupports(account, model) {
			continue
		}
		if r.allowsAccountTarget(account, model) {
			return true
		}
	}
	return false
}

// A catalogue can match any account. Dispatch must check the actual account.
func (r *ModelListRestriction) allowsAccountTarget(account *Account, model string) bool {
	if r == nil || !r.upstream {
		return true
	}
	upstream := accountUpstreamBillingModel(account, model)
	return upstream != "" && !checkRestricted(r.lk, r.groupID, upstream)
}

func (r *ModelListRestriction) accountServesPlatform(account *Account) bool {
	if r.custom {
		return account.Platform == PlatformCustom
	}
	if account.Platform == r.lk.platform {
		return true
	}
	return account.Platform == PlatformAntigravity && account.IsMixedSchedulingEnabled() &&
		(r.lk.platform == PlatformAnthropic || r.lk.platform == PlatformGemini)
}

// accountSupports mirrors the scheduler's model support filter for the
// group's platform: OpenAI groups use the plain account whitelist, the other
// gateways use isModelSupportedByAccount (antigravity, Bedrock and Anthropic
// OAuth normalisation).
func (r *ModelListRestriction) accountSupports(account *Account, model string) bool {
	if r.lk.platform == PlatformOpenAI {
		return account.IsModelSupported(model)
	}
	return accountSupportsRequestedModel(account, model)
}

func (r *ModelListRestriction) accountList() []Account {
	if !r.loaded {
		r.loaded = true
		if r.loadAccount != nil {
			r.accounts = r.loadAccount()
		}
	}
	return r.accounts
}

// Filter keeps allowed entries in order. A trailing-* entry, which no client
// can request literally, is replaced by the channel's priced models it covers.
// The result is non-nil so callers never fall back to an unfiltered default list.
func (r *ModelListRestriction) Filter(models []string) []string {
	if r == nil {
		return models
	}
	out := make([]string, 0, len(models))
	seen := make(map[string]struct{}, len(models))
	add := func(model string) {
		if _, ok := seen[model]; ok || !r.Allows(model) {
			return
		}
		seen[model] = struct{}{}
		out = append(out, model)
	}
	var priced []string
	for _, model := range models {
		model = strings.TrimSpace(model)
		if !strings.HasSuffix(model, wildcardSuffix) {
			add(model)
			continue
		}
		if priced == nil {
			priced = r.pricedModels()
		}
		for _, candidate := range priced {
			if matchWildcard(model, candidate) {
				add(candidate)
			}
		}
	}
	return out
}

// pricedModels lists the concrete channel prices for the group's platform.
func (r *ModelListRestriction) pricedModels() []string {
	out := []string{}
	seen := make(map[string]struct{})
	collect := func(entries []ChannelModelPricing, accepts func(string) bool) {
		for _, pricing := range entries {
			if !accepts(pricing.Platform) {
				continue
			}
			for _, model := range pricing.Models {
				model = strings.TrimSpace(model)
				if model == "" || strings.HasSuffix(model, wildcardSuffix) {
					continue
				}
				if _, ok := seen[model]; !ok {
					seen[model] = struct{}{}
					out = append(out, model)
				}
			}
		}
	}
	collect(r.lk.channel.ModelPricing, func(p string) bool { return p == "" || isPlatformPricingMatch(r.lk.platform, p) })

	return out
}
