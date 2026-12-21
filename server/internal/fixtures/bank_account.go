package fixtures

import (
	"fmt"
	"testing"

	"github.com/benbjohnson/clock"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/monetr/monetr/server/internal/testutils"
	"github.com/monetr/monetr/server/models"
	"github.com/monetr/monetr/server/repository"
	"github.com/stretchr/testify/require"
)

func ReadBankAccounts(
	t *testing.T,
	clock clock.Clock,
	link models.Link,
) []models.BankAccount {
	require.NotZero(t, link.LinkId, "link id must be included")
	require.NotZero(t, link.AccountId, "link id must be included")

	log := testutils.GetLog(t)
	db := testutils.GetPgDatabase(t)
	repo := repository.NewRepositoryFromSession(
		clock,
		link.CreatedBy,
		link.AccountId,
		db,
		log,
	)

	bankAccounts, err := repo.GetBankAccountsByLinkId(
		t.Context(),
		link.LinkId,
	)
	require.NoError(t, err, "must be able to read bank accounts")

	return bankAccounts
}

func GivenIHaveABankAccount(
	t *testing.T,
	clock clock.Clock,
	link *models.Link,
	accountType models.BankAccountType,
	subType models.BankAccountSubType,
) models.BankAccount {
	require.NotNil(t, link, "link must actually be provided")
	require.NotZero(t, link.LinkId, "link id must be included")
	require.NotZero(t, link.AccountId, "link id must be included")

	log := testutils.GetLog(t)
	db := testutils.GetPgDatabase(t)
	repo := repository.NewRepositoryFromSession(
		clock,
		link.CreatedBy,
		link.AccountId,
		db,
		log,
	)

	current := int64(gofakeit.Number(2000, 100000))
	available := current - int64(gofakeit.Number(100, 2000))

	// By doing this as an array, its actually a pointer. And can be updated by reference.
	banks := []*models.BankAccount{
		{
			AccountId:        link.AccountId,
			Account:          link.Account,
			LinkId:           link.LinkId,
			Link:             link,
			AvailableBalance: available,
			CurrentBalance:   current,
			Currency:         "USD",
			Mask:             new(gofakeit.Numerify("####")),
			Name:             "E-ACCOUNT",
			AccountType:      accountType,
			AccountSubType:   subType,
			LastUpdated:      clock.Now(),
		},
	}

	err := repo.CreateBankAccounts(t.Context(), banks...)
	require.NoError(t, err, "must seed bank account")
	require.NotZero(
		t,
		banks[0].BankAccountId,
		"bank account Id must have been set",
	)

	return *banks[0]
}

func GivenIHaveAPlaidBankAccount(
	t *testing.T,
	clock clock.Clock,
	link *models.Link,
	accountType models.BankAccountType,
	subType models.BankAccountSubType,
) models.BankAccount {
	require.NotNil(t, link, "link must actually be provided")
	require.NotZero(t, link.LinkId, "link id must be included")
	require.NotZero(t, link.AccountId, "link id must be included")
	require.NotZero(t, link.PlaidLinkId, "link plaid link id must be included")

	log := testutils.GetLog(t)
	db := testutils.GetPgDatabase(t)
	repo := repository.NewRepositoryFromSession(
		clock,
		link.CreatedBy,
		link.AccountId,
		db,
		log,
	)

	current := int64(gofakeit.Number(2000, 100000))
	available := current - int64(gofakeit.Number(100, 2000))

	plaidBankAccount := models.PlaidBankAccount{
		AccountId:    link.AccountId,
		PlaidLinkId:  *link.PlaidLinkId,
		PlaidId:      gofakeit.UUID(),
		Name:         "E-ACCOUNT",
		OfficialName: "E-ACCOUNT",
		Mask:         gofakeit.Numerify("####"),
		CreatedAt:    clock.Now(),
		CreatedBy:    link.CreatedBy,
	}
	require.NoError(
		t,
		repo.CreatePlaidBankAccount(t.Context(), &plaidBankAccount),
		"must be able to create the plaid bank account record",
	)

	bankAccount := models.BankAccount{
		AccountId:          link.AccountId,
		Account:            link.Account,
		LinkId:             link.LinkId,
		Link:               link,
		PlaidBankAccountId: &plaidBankAccount.PlaidBankAccountId,
		PlaidBankAccount:   &plaidBankAccount,
		AvailableBalance:   available,
		CurrentBalance:     current,
		Mask:               new(gofakeit.Numerify("####")),
		Name:               "E-ACCOUNT",
		AccountType:        accountType,
		AccountSubType:     subType,
		LastUpdated:        clock.Now(),
		CreatedAt:          clock.Now(),
	}

	require.NoError(
		t,
		repo.CreateBankAccounts(t.Context(), &bankAccount),
		"must seed bank account",
	)
	require.NotZero(
		t,
		bankAccount.BankAccountId,
		"bank account Id must have been set",
	)

	return bankAccount
}

func GivenIHaveALunchFlowBankAccount(
	t *testing.T,
	clock clock.Clock,
	link *models.Link,
) models.BankAccount {
	require.NotNil(t, link, "link must actually be provided")
	require.NotZero(t, link.LinkId, "link id must be included")
	require.NotZero(t, link.AccountId, "link id must be included")
	require.NotZero(
		t,
		link.LunchFlowLinkId,
		"link lunch flow link id must be included",
	)

	log := testutils.GetLog(t)
	db := testutils.GetPgDatabase(t)
	repo := repository.NewRepositoryFromSession(
		clock,
		link.CreatedBy,
		link.AccountId,
		db,
		log,
	)

	current := int64(gofakeit.Number(2000, 100000))
	available := current - int64(gofakeit.Number(100, 2000))

	lunchFlowBankAccount := models.LunchFlowBankAccount{
		AccountId:       link.AccountId,
		LunchFlowLinkId: *link.LunchFlowLinkId,
		LunchFlowLink:   link.LunchFlowLink,
		LunchFlowId:     fmt.Sprint(gofakeit.Number(1000, 10000000)),
		LunchFlowStatus: models.LunchFlowBankAccountExternalStatusActive,
		Name:            "Primary Checking - 1234",
		InstitutionName: "Lehman Brothers",
		Provider:        "Bogus",
		Currency:        "USD",
		Status:          models.LunchFlowBankAccountStatusActive,
		CurrentBalance:  current,
		CreatedBy:       link.CreatedBy,
		UpdatedAt:       clock.Now(),
	}

	require.NoError(
		t,
		repo.CreateLunchFlowBankAccount(t.Context(), &lunchFlowBankAccount),
		"Must be able to create the Lunch Flow bank account record",
	)

	bankAccount := models.BankAccount{
		AccountId:              link.AccountId,
		Account:                link.Account,
		LinkId:                 link.LinkId,
		Link:                   link,
		LunchFlowBankAccountId: &lunchFlowBankAccount.LunchFlowBankAccountId,
		LunchFlowBankAccount:   &lunchFlowBankAccount,
		AvailableBalance:       available,
		CurrentBalance:         current,
		Mask:                   new(gofakeit.Numerify("####")),
		Name:                   "E-ACCOUNT",
		AccountType:            models.DepositoryBankAccountType,
		AccountSubType:         models.CheckingBankAccountSubType,
		LastUpdated:            clock.Now(),
		CreatedAt:              clock.Now(),
	}

	require.NoError(
		t,
		repo.CreateBankAccounts(t.Context(), &bankAccount),
		"must seed bank account",
	)
	require.NotZero(
		t,
		bankAccount.BankAccountId,
		"bank account Id must have been set",
	)

	return bankAccount
}

func GivenIHaveASimpleFinBankAccount(
	t *testing.T,
	clock clock.Clock,
	link *models.Link,
) models.BankAccount {
	require.NotNil(t, link, "link must actually be provided")
	require.NotZero(t, link.LinkId, "link id must be included")
	require.NotZero(t, link.AccountId, "link account id must be included")
	require.NotZero(
		t,
		link.SimpleFinLinkId,
		"link simplefin link id must be included",
	)

	log := testutils.GetLog(t)
	db := testutils.GetPgDatabase(t)
	repo := repository.NewRepositoryFromSession(
		clock,
		link.CreatedBy,
		link.AccountId,
		db,
		log,
	)

	current := int64(gofakeit.Number(2000, 100000))
	available := current - int64(gofakeit.Number(100, 2000))

	simpleFinBankAccount := models.SimpleFinBankAccount{
		AccountId:        link.AccountId,
		SimpleFinLinkId:  *link.SimpleFinLinkId,
		SimpleFinLink:    link.SimpleFinLink,
		SimpleFinId:      fmt.Sprintf("ACT-%s", gofakeit.UUID()),
		ConnectionId:     fmt.Sprintf("CON-%s", gofakeit.UUID()),
		Name:             "Primary Checking - 1234",
		InstitutionName:  "Lehman Brothers",
		Currency:         "USD",
		Status:           models.SimpleFinBankAccountStatusActive,
		CurrentBalance:   current,
		AvailableBalance: available,
		CreatedBy:        link.CreatedBy,
		UpdatedAt:        clock.Now(),
	}

	require.NoError(
		t,
		repo.CreateSimpleFinBankAccount(t.Context(), &simpleFinBankAccount),
		"must be able to create the simplefin bank account record",
	)

	bankAccount := models.BankAccount{
		AccountId:              link.AccountId,
		Account:                link.Account,
		LinkId:                 link.LinkId,
		Link:                   link,
		SimpleFinBankAccountId: &simpleFinBankAccount.SimpleFinBankAccountId,
		SimpleFinBankAccount:   &simpleFinBankAccount,
		AvailableBalance:       available,
		CurrentBalance:         current,
		Mask:                   new(gofakeit.Numerify("####")),
		Name:                   "E-ACCOUNT",
		AccountType:            models.DepositoryBankAccountType,
		AccountSubType:         models.CheckingBankAccountSubType,
		LastUpdated:            clock.Now(),
		CreatedAt:              clock.Now(),
	}

	require.NoError(
		t,
		repo.CreateBankAccounts(t.Context(), &bankAccount),
		"must seed bank account",
	)
	require.NotZero(
		t,
		bankAccount.BankAccountId,
		"bank account Id must have been set",
	)

	return bankAccount
}
