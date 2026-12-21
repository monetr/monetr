package repository_test

import (
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/repository"
	"github.com/stretchr/testify/assert"
)

func TestPlaidRepositoryBase_GetLink(t *testing.T) {
	t.Parallel()

	clock := clock.NewMock()
	db := testutils.GetPgDatabase(t)

	user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
	link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
	plaidLink := link.PlaidLink

	plaidRepo := repository.NewPlaidRepository(db)

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		readLink, err := plaidRepo.GetLink(
			t.Context(),
			link.AccountId,
			link.LinkId,
		)
		assert.NoError(t, err, "failed to retrieve link")
		assert.NotNil(t, readLink.PlaidLink, "must include plaid link child")
		assert.EqualValues(
			t,
			link.LinkId,
			readLink.LinkId,
			"link Id must match",
		)
		assert.EqualValues(
			t,
			plaidLink.PlaidLinkId,
			readLink.PlaidLink.PlaidLinkId,
			"plaid link Id must match",
		)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		readLink, err := plaidRepo.GetLink(
			t.Context(),
			link.AccountId,
			"link_bogus",
		)
		assert.EqualError(
			t,
			err,
			"failed to retrieve link: sql: no rows in result set",
		)
		assert.Nil(t, readLink, "link must be nil")
	})
}

func TestPlaidRepositoryBase_GetLinkByItemId(t *testing.T) {
	t.Parallel()

	clock := clock.NewMock()
	db := testutils.GetPgDatabase(t)

	user, _ := fixtures.GivenIHaveABasicAccount(t, clock)
	link := fixtures.GivenIHaveAPlaidLink(t, clock, user)
	plaidLink := link.PlaidLink

	plaidRepo := repository.NewPlaidRepository(db)

	t.Run("simple", func(t *testing.T) {
		t.Parallel()

		readLink, err := plaidRepo.GetLinkByItemId(
			t.Context(),
			plaidLink.PlaidId,
		)
		assert.NoError(t, err, "failed to retrieve link")
		assert.NotNil(t, readLink.PlaidLink, "must include plaid link child")
		assert.EqualValues(
			t,
			link.LinkId,
			readLink.LinkId,
			"link Id must match",
		)
		assert.EqualValues(
			t,
			plaidLink.PlaidLinkId,
			readLink.PlaidLink.PlaidLinkId,
			"plaid link Id must match",
		)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		readLink, err := plaidRepo.GetLinkByItemId(
			t.Context(),
			"not a real item id",
		)
		assert.EqualError(
			t,
			err,
			"failed to retrieve link by item Id: sql: no rows in result set",
		)
		assert.Nil(t, readLink, "link must be nil")
	})
}
