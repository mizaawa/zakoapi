package service

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	dbuser "github.com/Wei-Shaw/sub2api/ent/user"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const subscriptionPlansAvailabilityTTL = 30 * time.Second

// subscriptionPlansAvailabilityGeneration is bumped whenever plan CRUD changes
// the list, so every PaymentService drops its cached answer on the next read.
var subscriptionPlansAvailabilityGeneration atomic.Uint64

// InvalidateSubscriptionPlansAvailability forces the subscription-plan menu
// flag to be recomputed and wakes open payment-access long-polls.
func InvalidateSubscriptionPlansAvailability() {
	subscriptionPlansAvailabilityGeneration.Add(1)
	PaymentAccessChanged()
}

type PaymentAccess struct {
	Enabled          bool `json:"enabled"`
	Allowed          bool `json:"allowed"`
	ExclusiveEnabled bool `json:"exclusive_enabled"`
	// SubscriptionPlansAvailable tells the sidebar whether the administrator has
	// configured any purchasable subscription plan. When no plan exists the subscription-plan
	// tab has nothing to sell; transient read failures fail open so a database
	// hiccup never hides a working page.
	SubscriptionPlansAvailable bool `json:"subscription_plans_available"`
	// BalanceRechargeAvailable tells the sidebar whether the administrator still
	// sells balance top-ups. The purchase page carries both the top-up tab and the
	// subscription tab, so either offering keeps the entry reachable. Hiding the
	// whole entry when no plan exists locked exclusive-recharge users out of the
	// top-up page.
	BalanceRechargeAvailable bool `json:"balance_recharge_available"`
}

// ErrPaymentAccessDenied deliberately has no feature-specific public details.
// HTTP handlers render it exactly like an unknown route.
var ErrPaymentAccessDenied = infraerrors.NotFound("NOT_FOUND", "not found")

// HasExclusiveRechargeAccess checks the current grant for both payment requests
// and the WeChat OAuth handoff. Neither a cached user nor an admin role suffices.
func HasExclusiveRechargeAccess(ctx context.Context, client *dbent.Client, userID int64) (bool, error) {
	if userID <= 0 {
		return false, nil
	}
	if client == nil {
		return false, fmt.Errorf("payment user repository is unavailable")
	}
	return client.User.Query().Where(
		dbuser.IDEQ(userID), dbuser.StatusEQ(StatusActive), dbuser.ExclusiveRechargeEnabledEQ(true),
	).Exist(ctx)
}

// GetPaymentAccess only discloses offerings after the user's access is confirmed.
func (s *PaymentService) GetPaymentAccess(ctx context.Context, userID int64) (*PaymentAccess, error) {
	access, err := s.paymentAccess(ctx, userID)
	if err == nil && access.Allowed {
		access.SubscriptionPlansAvailable = s.subscriptionPlansAvailable(ctx)
	}
	return access, err
}

// Both the sidebar and user-initiated operations use the same uncached decision.
// A refusal returns no feature flags, even when the plan catalog is populated.
func (s *PaymentService) paymentAccess(ctx context.Context, userID int64) (*PaymentAccess, error) {
	if s.configService == nil || s.configService.settingRepo == nil {
		return nil, fmt.Errorf("payment configuration is unavailable")
	}
	values, err := s.configService.settingRepo.GetMultiple(ctx, []string{
		SettingPaymentEnabled,
		SettingPaymentExclusiveEnabled,
		SettingBalancePayDisabled,
	})
	if err != nil {
		return nil, fmt.Errorf("get payment access settings: %w", err)
	}
	if values[SettingPaymentEnabled] != "true" {
		return &PaymentAccess{}, nil
	}
	exclusive := paymentExclusiveEnabled(values[SettingPaymentExclusiveEnabled])
	if exclusive {
		granted, err := HasExclusiveRechargeAccess(ctx, s.entClient, userID)
		if err != nil {
			return nil, err
		}
		if !granted {
			return &PaymentAccess{}, nil
		}
	}
	return &PaymentAccess{
		Enabled:                  true,
		Allowed:                  true,
		ExclusiveEnabled:         exclusive,
		BalanceRechargeAvailable: values[SettingBalancePayDisabled] != "true",
	}, nil
}

// subscriptionPlansAvailable checks for at least one purchasable plan.
// The lookup is intentionally fail-open: hiding the user's subscription entry
// because of a transient database error would look like a product regression.
//
// The payment-access long-poll re-reads this value every few seconds, so the
// count is cached briefly; an administrator changing the plan list sees the
// menu update on the next cache expiry without a per-tick table scan.
func (s *PaymentService) subscriptionPlansAvailable(ctx context.Context) bool {
	if s == nil || s.entClient == nil {
		return true
	}
	now := time.Now()
	generation := subscriptionPlansAvailabilityGeneration.Load()
	s.plansAvailabilityMu.Lock()
	if now.Before(s.plansAvailabilityExpires) && s.plansAvailabilityGeneration == generation {
		value := s.plansAvailabilityValue
		s.plansAvailabilityMu.Unlock()
		return value
	}
	s.plansAvailabilityMu.Unlock()

	available, err := purchasablePlans(s.entClient).Exist(ctx)
	if err != nil {
		return true
	}
	s.plansAvailabilityMu.Lock()
	s.plansAvailabilityValue = available
	s.plansAvailabilityGeneration = generation
	s.plansAvailabilityExpires = now.Add(subscriptionPlansAvailabilityTTL)
	s.plansAvailabilityMu.Unlock()
	return available
}

func (s *PaymentService) RequirePaymentAccess(ctx context.Context, userID int64) error {
	access, err := s.paymentAccess(ctx, userID)
	if err != nil {
		return err
	}
	if !access.Enabled || !access.Allowed {
		return ErrPaymentAccessDenied
	}
	return nil
}
