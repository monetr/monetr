package ofx

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/elliotcourant/gofx"
	"github.com/monetr/monetr/server/internal/fixtures"
	"github.com/stretchr/testify/assert"
)

func TestParseDate(t *testing.T) {
	t.Parallel()

	t.Run("standard format", func(t *testing.T) {
		t.Parallel()

		ofxDate := "20240104164454.232"
		result, err := ParseDate(ofxDate, time.UTC)
		assert.NoError(
			t,
			err,
			"must be able to parse a known good OFX timestamp",
		)
		assert.EqualValues(
			t,
			time.Date(2024, 1, 4, 16, 44, 54, 232000000, time.UTC),
			result,
		)
	})

	t.Run("normal alternative format", func(t *testing.T) {
		t.Parallel()

		// See: https://github.com/monetr/monetr/issues/2362
		ofxDate := "20250124120000"
		result, err := ParseDate(ofxDate, time.UTC)
		assert.NoError(
			t,
			err,
			"must be able to parse the alternative OFX timestamp",
		)
		assert.EqualValues(
			t,
			time.Date(2025, 1, 24, 12, 0, 0, 0, time.UTC),
			result,
		)
	})

	t.Run("weirder alternative format", func(t *testing.T) {
		t.Parallel()

		// See: https://github.com/monetr/monetr/issues/2380
		ofxDate := "20240101000000[-6:CST]"
		result, err := ParseDate(ofxDate, time.UTC)
		assert.NoError(
			t,
			err,
			"must be able to parse the alternative OFX timestamp",
		)
		assert.EqualValues(
			t,
			time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			result,
		)
	})

	t.Run("date format without timestamp", func(t *testing.T) {
		t.Parallel()

		// See: https://github.com/monetr/monetr/issues/2575
		ofxDate := "20250101"
		result, err := ParseDate(ofxDate, time.UTC)
		assert.NoError(
			t,
			err,
			"must be able to parse the alternative OFX timestamp",
		)
		assert.EqualValues(
			t,
			time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			result,
		)
	})

	t.Run("invalid input", func(t *testing.T) {
		t.Parallel()

		ofxDate := "January 01, 2025"
		result, err := ParseDate(ofxDate, time.UTC)
		assert.EqualError(
			t,
			err,
			"failed to parse OFX timestamp [January 01, 2025], found 0 matching patterns",
		)
		assert.True(t, result.IsZero(), "date returned must be zero")
	})
}

func TestParse(t *testing.T) {
	t.Parallel()

	t.Run("nfcu", func(t *testing.T) {
		t.Parallel()

		reader := bytes.NewReader(GetFixtures(t, "sample-nfcu.qfx"))

		result, err := ParseFile(t.Context(), reader)
		assert.NoError(
			t,
			err,
			"must not return an error parsing known valid file",
		)
		assert.NotNil(t, result, "resulting OFX object should not be nil")
		assert.NotNil(
			t,
			result.SIGNONMSGSRSV1,
			"sign on message response must not be nil",
		)
		assert.NotNil(
			t,
			result.BANKMSGSRSV1,
			"bank message response must not be nil",
		)
	})

	t.Run("nfcu wrapped", func(t *testing.T) {
		t.Parallel()

		reader := bytes.NewReader(GetFixtures(t, "sample-nfcu-wrapped.qfx"))

		result, err := ParseFile(t.Context(), reader)
		assert.NoError(
			t,
			err,
			"must not return an error parsing known valid file",
		)
		assert.NotNil(t, result, "resulting OFX object should not be nil")
		assert.NotNil(
			t,
			result.SIGNONMSGSRSV1,
			"sign on message response must not be nil",
		)
		assert.NotNil(
			t,
			result.BANKMSGSRSV1,
			"bank message response must not be nil",
		)
	})

	t.Run("nfcu 2", func(t *testing.T) {
		t.Parallel()

		reader := bytes.NewReader(GetFixtures(t, "sample-nfcu-2.qfx"))

		result, err := ParseFile(t.Context(), reader)
		assert.NoError(
			t,
			err,
			"must not return an error parsing known valid file",
		)
		assert.NotNil(t, result, "resulting OFX object should not be nil")
		assert.NotNil(
			t,
			result.SIGNONMSGSRSV1,
			"sign on message response must not be nil",
		)
		assert.NotNil(
			t,
			result.BANKMSGSRSV1,
			"bank message response must not be nil",
		)
	})

	t.Run("us bank", func(t *testing.T) {
		t.Parallel()

		reader := bytes.NewReader(GetFixtures(t, "sample-usbank.qfx"))

		result, err := ParseFile(t.Context(), reader)
		assert.NoError(
			t,
			err,
			"must not return an error parsing known valid file",
		)
		assert.NotNil(t, result, "resulting OFX object should not be nil")
		assert.NotNil(
			t,
			result.SIGNONMSGSRSV1,
			"sign on message response must not be nil",
		)
		assert.NotNil(
			t,
			result.CREDITCARDMSGSRSV1,
			"credit card message response must not be nil",
		)
	})

	t.Run("no curdef MXN", func(t *testing.T) {
		t.Parallel()

		reader := bytes.NewReader(fixtures.LoadFile(t, "no-curdef-mxn.ofx"))

		result, err := ParseFile(t.Context(), reader)
		assert.NoError(
			t,
			err,
			"must not return an error parsing known valid file",
		)
		assert.NotNil(t, result, "resulting OFX object should not be nil")
		assert.NotNil(
			t,
			result.SIGNONMSGSRSV1,
			"sign on message response must not be nil",
		)
		assert.NotNil(
			t,
			result.BANKMSGSRSV1,
			"bank message response must not be nil",
		)
	})

	t.Run("non-utf8 OFX", func(t *testing.T) {
		t.Parallel()

		reader := bytes.NewReader(GetFixtures(t, "sample-non-utf8.qfx"))

		result, err := ParseFile(t.Context(), reader)
		assert.NoError(
			t,
			err,
			"must not return an error parsing known valid file",
		)
		assert.NotNil(t, result, "resulting OFX object should not be nil")
		assert.NotNil(
			t,
			result.SIGNONMSGSRSV1,
			"sign on message response must not be nil",
		)
		assert.NotNil(
			t,
			result.BANKMSGSRSV1,
			"bank message response must not be nil",
		)
	})

	t.Run("non-utf8 XML", func(t *testing.T) {
		t.Parallel()

		reader := bytes.NewReader(GetFixtures(t, "sample-non-utf8-xml.qfx"))

		result, err := ParseFile(t.Context(), reader)
		assert.NoError(
			t,
			err,
			"must not return an error parsing known valid file",
		)
		assert.NotNil(t, result, "resulting OFX object should not be nil")
		assert.NotNil(
			t,
			result.SIGNONMSGSRSV1,
			"sign on message response must not be nil",
		)
		assert.NotNil(
			t,
			result.BANKMSGSRSV1,
			"bank message response must not be nil",
		)
	})

	t.Run("deeply nested garbage", func(t *testing.T) {
		t.Parallel()

		// This used to take about an hour of CPU to fail, it should fail right
		// away now. If it regresses the timeout cuts it off and the error will be
		// the context error instead of the depth error.
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		data := bytes.Repeat([]byte("<A>"), (6*1024*1024)/3)
		result, err := ParseFile(ctx, bytes.NewReader(data))
		assert.EqualError(
			t,
			err,
			"failed to parse: OFX data is nested too deep, more than [64] levels at index [64]",
		)
		assert.Nil(t, result, "result should be nil")
	})

	t.Run("cancelled context", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		reader := bytes.NewReader(GetFixtures(t, "sample-nfcu.qfx"))

		result, err := ParseFile(ctx, reader)
		assert.EqualError(
			t,
			err,
			"failed to parse: failed to tokenize OFX data: context canceled",
		)
		assert.Nil(t, result, "result should be nil")
	})
}

func TestParseTransactionAmount(t *testing.T) {
	t.Parallel()

	t.Run("debit", func(t *testing.T) {
		t.Parallel()

		txn := gofx.StatementTransaction{
			TRNTYPE: "DEBIT",
			TRNAMT:  "-123.45",
		}

		result, err := ParseTransactionAmount(txn, "USD")
		assert.NoError(t, err, "must be able to parse amount")
		assert.EqualValues(t, 12345, result, "must be the expected amount")
	})

	t.Run("credit", func(t *testing.T) {
		t.Parallel()

		txn := gofx.StatementTransaction{
			TRNTYPE: "CREDIT",
			TRNAMT:  "123.45",
		}

		result, err := ParseTransactionAmount(txn, "USD")
		assert.NoError(t, err, "must be able to parse amount")
		assert.EqualValues(t, -12345, result, "must be the expected amount")
	})

	t.Run("other", func(t *testing.T) {
		t.Parallel()

		txn := gofx.StatementTransaction{
			// Default to debit behavior if it cannot be handled normally.
			TRNTYPE: "ATM",
			TRNAMT:  "123.45",
		}

		result, err := ParseTransactionAmount(txn, "USD")
		assert.NoError(t, err, "must be able to parse amount")
		assert.EqualValues(t, 12345, result, "must be the expected amount")
	})
}
