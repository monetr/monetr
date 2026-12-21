package currency_test

import (
	"math"
	"testing"

	"github.com/monetr/monetr/server/currency"
	"github.com/stretchr/testify/assert"
)

func TestParseFloatToAmount(t *testing.T) {
	t.Parallel()

	t.Run("simple float to amount", func(t *testing.T) {
		t.Parallel()

		// From https://github.com/monetr/monetr/issues/2594 to make sure there is
		// no regression going forward.
		input := 575.67
		result, err := currency.ParseFloatToAmount(input, "USD")
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 57567, result, "should")
	})

	t.Run("negative float", func(t *testing.T) {
		t.Parallel()

		result, err := currency.ParseFloatToAmount(-12.34, "USD")
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, -1234, result, "should return an exact int64")
	})

	t.Run("float32", func(t *testing.T) {
		t.Parallel()

		result, err := currency.ParseFloatToAmount(float32(0.1), "USD")
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 10, result, "should return an exact int64")
	})

	t.Run("big float without an exponent", func(t *testing.T) {
		t.Parallel()

		// fmt.Sprint would have given us 1e+07 here
		result, err := currency.ParseFloatToAmount(10000000.0, "USD")
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(
			t,
			1000000000,
			result,
			"should return an exact int64",
		)
	})

	t.Run("JPY float", func(t *testing.T) {
		t.Parallel()

		result, err := currency.ParseFloatToAmount(1234.0, "JPY")
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 1234, result, "should return an exact int64")
	})

	t.Run("unsupported currency", func(t *testing.T) {
		t.Parallel()

		result, err := currency.ParseFloatToAmount(1.0, "DEM")
		assert.EqualError(
			t,
			err,
			"failed to get currency information [DEM]: currency not supported",
		)
		assert.Zero(t, result)
	})
}

func TestParseCurrency(t *testing.T) {
	t.Parallel()

	mustGetCurrency := func(t *testing.T, locale, code string) currency.Currency {
		result, err := currency.GetCurrency(locale, code)
		assert.NoError(t, err, "should be able to get the currency")
		return result
	}

	t.Run("EUR", func(t *testing.T) {
		result, err := currency.ParseCurrency(
			"1239.99",
			mustGetCurrency(t, "en", "EUR"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 123999, result, "should return an exact int64")
	})

	t.Run("EUR whole number", func(t *testing.T) {
		result, err := currency.ParseCurrency(
			"1239",
			mustGetCurrency(t, "en", "EUR"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 123900, result, "should return an exact int64")
	})

	t.Run("huge number USD", func(t *testing.T) {
		// Unlike the old implementation, this implementation can handle huge
		// numbers without rounding issues.
		result, err := currency.ParseCurrency(
			"23456789123456789.99",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(
			t,
			int64(2345678912345678999),
			result,
			"should return an exact int64",
		)
	})

	t.Run("USD with grouping", func(t *testing.T) {
		// This used to eat the digit after the comma
		result, err := currency.ParseCurrency(
			"1,234.56",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 123456, result, "should return an exact int64")
	})

	t.Run("negative USD with grouping", func(t *testing.T) {
		result, err := currency.ParseCurrency(
			"-1,234,567.89",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(
			t,
			-123456789,
			result,
			"should return an exact int64",
		)
	})

	t.Run("EUR in german", func(t *testing.T) {
		// German flips the separators around
		result, err := currency.ParseCurrency(
			"1.234,56",
			mustGetCurrency(t, "de", "EUR"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 123456, result, "should return an exact int64")
	})

	t.Run("EUR in french", func(t *testing.T) {
		// French groups with a narrow no-break space which is more than one byte
		result, err := currency.ParseCurrency(
			"1\u202f234,56",
			mustGetCurrency(t, "fr", "EUR"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 123456, result, "should return an exact int64")
	})

	t.Run("CHF in swiss german", func(t *testing.T) {
		result, err := currency.ParseCurrency(
			"1'234.56",
			mustGetCurrency(t, "de-CH", "CHF"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 123456, result, "should return an exact int64")
	})

	t.Run("CVE in cape verde", func(t *testing.T) {
		// Escudos use $ as the decimal separator
		result, err := currency.ParseCurrency(
			"1$50",
			mustGetCurrency(t, "pt-CV", "CVE"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 150, result, "should return an exact int64")
	})

	t.Run("JPY has no decimal places", func(t *testing.T) {
		result, err := currency.ParseCurrency(
			"1,234",
			mustGetCurrency(t, "ja", "JPY"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 1234, result, "should return an exact int64")
	})

	t.Run("BHD has three decimal places", func(t *testing.T) {
		result, err := currency.ParseCurrency(
			"1.234",
			mustGetCurrency(t, "en", "BHD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 1234, result, "should return an exact int64")
	})

	t.Run("blank separators use the defaults", func(t *testing.T) {
		t.Parallel()

		result, err := currency.ParseCurrency("1,234.56", currency.Currency{
			Code:             "USD",
			FractionalDigits: 2,
		})
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 123456, result, "should return an exact int64")
	})

	t.Run("negative", func(t *testing.T) {
		// This used to spin forever
		result, err := currency.ParseCurrency(
			"-5.00",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, -500, result, "should return an exact int64")
	})

	t.Run("negative in parentheses", func(t *testing.T) {
		result, err := currency.ParseCurrency(
			"(5.00)",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, -500, result, "should return an exact int64")
	})

	t.Run("explicit positive sign", func(t *testing.T) {
		// Some banks put a + in front of deposits
		result, err := currency.ParseCurrency(
			"+12.34",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 1234, result, "should return an exact int64")
	})

	t.Run("locale minus sign", func(t *testing.T) {
		// Finnish uses a real minus sign, but a plain - should still work too
		fi := mustGetCurrency(t, "fi", "EUR")
		result, err := currency.ParseCurrency("\u221212,50", fi)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, -1250, result, "should return an exact int64")

		result, err = currency.ParseCurrency("-12,50", fi)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, -1250, result, "should return an exact int64")
	})

	t.Run("locale minus sign with left-to-right mark", func(t *testing.T) {
		// Arabic has a left-to-right mark in front of the minus sign, it should
		// work with the mark, without it, and with just a plain -
		ar := mustGetCurrency(t, "ar-EG", "EGP")
		for _, input := range []string{"\u200e-5.00", "-5.00"} {
			result, err := currency.ParseCurrency(input, ar)
			assert.NoError(t, err, "should not return an error for %q", input)
			assert.EqualValues(
				t,
				-500,
				result,
				"should return an exact int64 for %q",
				input,
			)
		}

		// Persian is both, a left-to-right mark and a real minus sign
		fa := mustGetCurrency(t, "fa", "IRR")
		for _, input := range []string{"\u200e\u22125", "\u22125", "-5"} {
			result, err := currency.ParseCurrency(input, fa)
			assert.NoError(t, err, "should not return an error for %q", input)
			assert.EqualValues(
				t,
				-5,
				result,
				"should return an exact int64 for %q",
				input,
			)
		}
	})

	t.Run("minus sign from another locale is not accepted", func(t *testing.T) {
		// en only uses a plain -, so the finnish minus sign is garbage here
		result, err := currency.ParseCurrency(
			"\u22125.00",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.Error(t, err, "should not parse a minus sign en doesn't use")
		assert.Zero(t, result)
	})

	t.Run("trailing negative", func(t *testing.T) {
		usd := mustGetCurrency(t, "en", "USD")
		for _, input := range []string{"5.00-", "5.00 -"} {
			result, err := currency.ParseCurrency(input, usd)
			assert.NoError(t, err, "should not return an error for %q", input)
			assert.EqualValues(
				t,
				-500,
				result,
				"should return an exact int64 for %q",
				input,
			)
		}
	})

	t.Run("space after the negative", func(t *testing.T) {
		usd := mustGetCurrency(t, "en", "USD")
		for _, input := range []string{"- 5.00", "( 5.00 )"} {
			result, err := currency.ParseCurrency(input, usd)
			assert.NoError(t, err, "should not return an error for %q", input)
			assert.EqualValues(
				t,
				-500,
				result,
				"should return an exact int64 for %q",
				input,
			)
		}
	})

	t.Run("CAD with or without a symbol", func(t *testing.T) {
		// In en the symbol for CAD is CA$ but the narrow symbol is just $, banks
		// will write either one or neither.
		cad := mustGetCurrency(t, "en", "CAD")
		assert.Equal(
			t,
			"CA$",
			cad.Symbol,
			"en should use CA$ as the symbol for CAD",
		)
		assert.Equal(
			t,
			"$",
			cad.NarrowSymbol,
			"en should use $ as the narrow symbol for CAD",
		)

		for _, input := range []string{
			"13.64",
			"CA$13.64",
			"$13.64",
			"CA$ 13.64",
			"$ 13.64",
			"+CA$13.64",
			"+$13.64",
			"13.64CA$",
			"13.64$",
			"13.64 CA$",
			"13.64 $",
		} {
			result, err := currency.ParseCurrency(input, cad)
			assert.NoError(t, err, "should not return an error for %q", input)
			assert.EqualValues(
				t,
				1364,
				result,
				"should return an exact int64 for %q",
				input,
			)
		}
	})

	t.Run("negative CAD with or without a symbol", func(t *testing.T) {
		cad := mustGetCurrency(t, "en", "CAD")
		for _, input := range []string{
			"-13.64",
			"-CA$13.64",
			"-$13.64",
			"CA$-13.64",
			"$-13.64",
			"- CA$ 13.64",
			"(CA$13.64)",
			"($13.64)",
			"13.64 CA$-",
			"13.64 $-",
		} {
			result, err := currency.ParseCurrency(input, cad)
			assert.NoError(t, err, "should not return an error for %q", input)
			assert.EqualValues(
				t,
				-1364,
				result,
				"should return an exact int64 for %q",
				input,
			)
		}
	})

	t.Run("symbol from another currency is not accepted", func(t *testing.T) {
		cad := mustGetCurrency(t, "en", "CAD")
		for _, input := range []string{"€13.64", "US$13.64", "13.64 €"} {
			result, err := currency.ParseCurrency(input, cad)
			assert.Error(t, err, "should return an error for %q", input)
			assert.Zero(t, result, "should not return a value for %q", input)
		}
	})

	t.Run("only a symbol is not a number", func(t *testing.T) {
		cad := mustGetCurrency(t, "en", "CAD")
		for _, input := range []string{"CA$", "$", "-$"} {
			result, err := currency.ParseCurrency(input, cad)
			assert.EqualError(
				t,
				err,
				"failed to parse currency "+input+" - CAD, no number found",
				"should return an error for %q", input,
			)
			assert.Zero(t, result, "should not return a value for %q", input)
		}
	})

	t.Run("extra decimal places are truncated", func(t *testing.T) {
		result, err := currency.ParseCurrency(
			"1.2349",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 123, result, "should return an exact int64")
	})

	t.Run("extra decimal places round up", func(t *testing.T) {
		result, err := currency.ParseCurrency(
			"1.006",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 101, result, "should return an exact int64")

		result, err = currency.ParseCurrency(
			"-1.006",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, -101, result, "should return an exact int64")
	})

	t.Run("extra decimal place of 5 rounds up", func(t *testing.T) {
		// This used to only round up on 6 or higher, so 1.005 came out as 100
		result, err := currency.ParseCurrency(
			"1.005",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 101, result, "should return an exact int64")

		result, err = currency.ParseCurrency(
			"-1.005",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, -101, result, "should return an exact int64")

		// But 4 still doesn't
		result, err = currency.ParseCurrency(
			"1.004",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 100, result, "should return an exact int64")
	})

	t.Run("garbage", func(t *testing.T) {
		// This also used to spin forever instead of returning an error
		result, err := currency.ParseCurrency(
			"12abc",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.EqualError(
			t,
			err,
			"failed to parse currency 12abc - USD, unexpected character a",
		)
		assert.Zero(t, result)
	})

	t.Run("blank", func(t *testing.T) {
		// These all used to parse as zero instead of returning an error
		usd := mustGetCurrency(t, "en", "USD")
		for _, input := range []string{"", "   ", "-", "+", ".", "()", "-.", ","} {
			result, err := currency.ParseCurrency(input, usd)
			assert.EqualError(
				t,
				err,
				"failed to parse currency "+input+" - USD, no number found",
				"should return an error for %q",
				input,
			)
			assert.Zero(t, result, "should return zero for %q", input)
		}
	})

	t.Run("zero is not blank", func(t *testing.T) {
		usd := mustGetCurrency(t, "en", "USD")
		for _, input := range []string{"0", "-0.00", ".0"} {
			result, err := currency.ParseCurrency(input, usd)
			assert.NoError(t, err, "should not return an error for %q", input)
			assert.Zero(t, result, "should return zero for %q", input)
		}
	})

	t.Run("only extra decimal places is not blank", func(t *testing.T) {
		// JPY has no decimal places, so the 5 here only ever gets rounded and
		// never parsed. It still counts as a number though.
		result, err := currency.ParseCurrency(
			".5",
			mustGetCurrency(t, "en", "JPY"),
		)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(t, 1, result, "should return an exact int64")
	})

	t.Run("largest and smallest int64", func(t *testing.T) {
		usd := mustGetCurrency(t, "en", "USD")
		result, err := currency.ParseCurrency("92233720368547758.07", usd)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(
			t,
			int64(math.MaxInt64),
			result,
			"should return an exact int64",
		)

		result, err = currency.ParseCurrency("-92233720368547758.08", usd)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(
			t,
			int64(math.MinInt64),
			result,
			"should return an exact int64",
		)
	})

	t.Run("overflow while parsing", func(t *testing.T) {
		// This used to wrap around to -2237899459361692521
		result, err := currency.ParseCurrency(
			"123456789123456789123456789.99",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.EqualError(
			t,
			err,
			"failed to parse currency 123456789123456789123456789.99 - USD, value is out of range",
		)
		assert.Zero(t, result)

		// One past the smallest int64
		result, err = currency.ParseCurrency(
			"-92233720368547758.09",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.EqualError(
			t,
			err,
			"failed to parse currency -92233720368547758.09 - USD, value is out of range",
		)
		assert.Zero(t, result)
	})

	t.Run("overflow while rounding", func(t *testing.T) {
		usd := mustGetCurrency(t, "en", "USD")
		// Rounding up lands exactly on the smallest int64 which is fine
		result, err := currency.ParseCurrency("-92233720368547758.079", usd)
		assert.NoError(t, err, "should not return an error")
		assert.EqualValues(
			t,
			int64(math.MinInt64),
			result,
			"should return an exact int64",
		)

		// But rounding up past it is not
		result, err = currency.ParseCurrency("-92233720368547758.089", usd)
		assert.EqualError(
			t,
			err,
			"failed to parse currency -92233720368547758.089 - USD, value is out of range",
		)
		assert.Zero(t, result)
	})

	t.Run("overflow while adding decimal places", func(t *testing.T) {
		// The whole number fits, but not once we add the cents to it
		result, err := currency.ParseCurrency(
			"92233720368547759",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.EqualError(
			t,
			err,
			"failed to parse currency 92233720368547759 - USD, value is out of range",
		)
		assert.Zero(t, result)
	})

	t.Run("overflow while making positive", func(t *testing.T) {
		// The negative side of an int64 is one bigger than the positive side, so
		// this fits while parsing but can't be flipped to positive
		result, err := currency.ParseCurrency(
			"92233720368547758.08",
			mustGetCurrency(t, "en", "USD"),
		)
		assert.EqualError(
			t,
			err,
			"failed to parse currency 92233720368547758.08 - USD, value is out of range",
		)
		assert.Zero(t, result)

		result, err = currency.ParseCurrency(
			"9223372036854775808",
			mustGetCurrency(t, "en", "JPY"),
		)
		assert.EqualError(
			t,
			err,
			"failed to parse currency 9223372036854775808 - JPY, value is out of range",
		)
		assert.Zero(t, result)
	})
}
