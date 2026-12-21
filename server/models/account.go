package models

import (
	"context"
	"time"

	"github.com/monetr/monetr/server/internal/myownsanity"
	"github.com/monetr/monetr/server/zoneinfo"
	"github.com/pkg/errors"
	"github.com/stripe/stripe-go/v81"
	"github.com/uptrace/bun"
)

var (
	_ bun.BeforeAppendModelHook = (*Account)(nil)
	_ Identifiable              = Account{}
)

type Account struct {
	bun.BaseModel `bun:"table:accounts,alias:account"`

	AccountId                     ID[Account]                `json:"accountId"               bun:"account_id,notnull,pk"`
	Timezone                      string                     `json:"timezone"                bun:"timezone,notnull,default:'UTC',nullzero"`
	Locale                        string                     `json:"locale"                  bun:"locale,notnull,nullzero"`
	StripeCustomerId              *string                    `json:"-"                       bun:"stripe_customer_id"`
	StripeSubscriptionId          *string                    `json:"-"                       bun:"stripe_subscription_id"`
	StripeWebhookLatestTimestamp  *time.Time                 `json:"-"                       bun:"stripe_webhook_latest_timestamp"`
	SubscriptionActiveUntil       *time.Time                 `json:"subscriptionActiveUntil" bun:"subscription_active_until"`
	SubscriptionStatus            *stripe.SubscriptionStatus `json:"subscriptionStatus"      bun:"subscription_status"`
	TrialEndsAt                   *time.Time                 `json:"trialEndsAt"             bun:"trial_ends_at"`
	TrialExpiryNotificationSentAt *time.Time                 `json:"-"                       bun:"trial_expiry_notification_sent_at"`
	CreatedAt                     time.Time                  `json:"createdAt"               bun:"created_at,notnull,nullzero"`
}

func (Account) IdentityPrefix() string {
	return "acct"
}

func (o *Account) BeforeAppendModel(
	ctx context.Context,
	query bun.Query,
) error {
	switch query.(type) {
	case *bun.InsertQuery:
		if o.AccountId.IsZero() {
			o.AccountId = NewID[Account]()
		}

		now := time.Now()
		if o.CreatedAt.IsZero() {
			o.CreatedAt = now
		}
	}

	return nil
}

func (a *Account) GetTimezone() (*time.Location, error) {
	location, err := zoneinfo.Timezone(a.Timezone)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to parse account timezone as location",
		)
	}

	return location, nil
}

// IsSubscriptionActive will return true if the SubscriptionActiveUntil date is
// not nill and is in the future. Even if the StripeSubscriptionId or
// StripeCustomerId is nil.
func (a *Account) IsSubscriptionActive(now time.Time) bool {
	activeUntil := myownsanity.MaxNonNilTime(
		a.SubscriptionActiveUntil,
		a.TrialEndsAt,
	)

	consideredActive := activeUntil != nil && activeUntil.After(now)

	// If for some reason the account does not have a subscription status, then
	// only consider the timestamps.
	if a.SubscriptionStatus == nil {
		return consideredActive
	}

	// If they do have a subscription status then only consider these two statuses
	// as active. All other statuses should be considered an inactive
	// subscription.
	switch *a.SubscriptionStatus {
	case stripe.SubscriptionStatusActive, stripe.SubscriptionStatusTrialing:
		return consideredActive
	default:
		return false
	}
}

// HasSubscription is used to determine if a "active" subscription has already
// been established for the account. This is active in the sense that the
// subscription is an accurate representation of their payment status for the
// application. The subscription could be past due, which would put the
// application in a "not usable" state; but the subscription would still be
// "active" because we would not want to create a new subscription.
func (a *Account) HasSubscription() bool {
	if a.SubscriptionStatus == nil {
		return false
	}

	switch *a.SubscriptionStatus {
	case
		stripe.SubscriptionStatusActive,
		stripe.SubscriptionStatusPastDue,
		stripe.SubscriptionStatusIncomplete,
		stripe.SubscriptionStatusUnpaid:
		// When the subscription is one of these statuses, then the current
		// subscription object should be used in stripe and a new object should not
		// be created.
		return a.StripeSubscriptionId != nil
	case
		stripe.SubscriptionStatusCanceled,
		stripe.SubscriptionStatusTrialing:
		// When the customer's subscription is canceled, it will not be re-used. A
		// new subscription should be created.
		return false
	default:
		return false
	}
}

// IsTrialing returns true if the trial is the primary active form of access for
// monetr. For example, if a user signs up for monetr but then subscribes
// shortly after starting. Their trial will still be active, but they will not
// be considered "trialing" because their subscription is active. They are
// considered trialing only when the trial end timestamp is in the future
// relative to the timestamp provided and there is not a subscription.
func (a *Account) IsTrialing(now time.Time) bool {
	// We are in a trial state when we do not have a subscription and the trial
	// ends at date is in the future.
	return !a.HasSubscription() &&
		a.TrialEndsAt != nil &&
		a.TrialEndsAt.After(now)
}
