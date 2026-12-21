package table_test

import (
	"testing"

	"github.com/monetr/monetr/server/datasources/table"
	"github.com/stretchr/testify/assert"
)

func TestDateSpec_Validate(t *testing.T) {
	t.Parallel()

	// DateSpec must have exactly one FieldRef (valid against the column set in
	// context) and a non-empty human-readable Format like YYYY-MM-DD.
	ctx := table.WithColumns(
		t.Context(),
		[]string{"Date", "PostDate", "Amount"},
	)
	cases := []struct {
		name    string
		spec    table.DateSpec
		wantErr string
	}{
		{
			name: "YYYY-MM-DD",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-MM-DD",
			},
			wantErr: "",
		},
		{
			name: "MM/DD/YYYY",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "MM/DD/YYYY",
			},
			wantErr: "",
		},
		{
			name: "M/D/YYYY single-digit",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "M/D/YYYY",
			},
			wantErr: "",
		},
		{
			name: "DD-MM-YY two-digit year",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "DD-MM-YY",
			},
			wantErr: "",
		},
		{
			name:    "empty",
			spec:    table.DateSpec{},
			wantErr: "failed to validate *table.DateSpec: fields: cannot be blank; format: cannot be blank.",
		},
		{
			name:    "missing fields",
			spec:    table.DateSpec{Format: "YYYY-MM-DD"},
			wantErr: "failed to validate *table.DateSpec: fields: cannot be blank.",
		},
		{
			name: "missing format",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
			},
			wantErr: "failed to validate *table.DateSpec: format: cannot be blank.",
		},
		{
			name: "too many fields",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}, {Name: "PostDate"}},
				Format: "YYYY-MM-DD",
			},
			wantErr: "failed to validate *table.DateSpec: fields: the length must be exactly 1.",
		},
		{
			name: "field not in headers",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "NotPresent"}},
				Format: "YYYY-MM-DD",
			},
			wantErr: "failed to validate *table.DateSpec: fields: (0: must match one of: (name: must be one of: [\"Date\", \"PostDate\", \"Amount\"].) or (derivedKind: cannot be blank; name: must be blank.).).",
		},
		{
			name: "field with name and derived",
			spec: table.DateSpec{
				Fields: []table.FieldRef{
					{Name: "Date", DerivedKind: table.DerivedKindRowNumber},
				},
				Format: "YYYY-MM-DD",
			},
			wantErr: "failed to validate *table.DateSpec: fields: (0: must match one of: (derivedKind: must be blank.) or (name: must be blank.).).",
		},
		{
			name: "format of junk letters",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "hello",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the year.",
		},
		{
			name: "format of only separators",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "---",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the year.",
		},
		{
			name: "format missing day",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-MM",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the day of the month.",
		},
		{
			name: "format missing year",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "MM-DD",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the year.",
		},
		{
			name: "format missing month",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-DD",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the month.",
		},
		{
			name: "format with two year tokens",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-YY-MM-DD",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the year.",
		},
		{
			// YYYY-MM-MM is exactly 10 chars, so Length passes and the input drives
			// the month regex straight into its "exactly one" failure.
			name: "format with two month tokens",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-MM-MM",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the month.",
		},
		{
			name: "format with two day tokens",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-MM-DD-DD",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the day of the month.",
		},
		{
			name: "format with three Y run",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYY-MM-DD",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the year.",
		},
		{
			name: "format with five Y run",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYYY-MM-DD",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the year.",
		},
		{
			name: "format with three M run",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-MMM-DD",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the month.",
		},
		{
			name: "format with three D run",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-MM-DDD",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the day of the month.",
		},
		{
			// 13 chars but the chars whitelist trips before the length rule, so the
			// foreign letter surfaces as the explicit character-class error.
			name: "format with foreign uppercase",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-HH-MM-DD",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format contains invalid characters.",
		},
		{
			// Lowercase m is not in the whitelist, but the month regex (which runs
			// before the char whitelist) fires first because [^M]* matches lowercase
			// runs and never finds an uppercase M.
			name: "format with lowercase m",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-mm-DD",
			},
			wantErr: "failed to validate *table.DateSpec: format: Date format does not include the month.",
		},
		{
			// Five characters: every Match rule passes but Length (6, 10) fails.
			name: "format under min length",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYMMD",
			},
			wantErr: "failed to validate *table.DateSpec: format: the length must be between 6 and 10.",
		},
		{
			// Eleven characters: every Match rule passes but Length (6, 10) fails.
			// Also covers the "trailing separator" footgun from earlier probing.
			name: "format over max length",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-MM-DD.",
			},
			wantErr: "failed to validate *table.DateSpec: format: the length must be between 6 and 10.",
		},
		{
			name: "format at min valid length",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YY-M-D",
			},
			wantErr: "",
		},
		{
			// All three separator classes (period, slash, dash) mixed in a single
			// format; accepted because the char whitelist allows any combination of
			// them.
			name: "format with mixed separators",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YY.MM/DD",
			},
			wantErr: "",
		},
		{
			// Space is in the separator whitelist, so space-separated formats
			// validate even though they're unusual.
			name: "format with space separator",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YY MM DD",
			},
			wantErr: "",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.spec.Validate(ctx)
			if tc.wantErr == "" {
				assert.NoError(t, err, "DateSpec must be accepted")
			} else {
				assert.EqualError(
					t,
					err,
					tc.wantErr,
					"DateSpec must be rejected with the expected message",
				)
			}
		})
	}
}

func TestDateSpec_GetTimeFormat(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		spec     table.DateSpec
		expected string
	}{
		{
			name: "YY-MM-DD",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YY-MM-DD",
			},
			expected: "06-01-02",
		},
		{
			name: "YYYY-MM-DD",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-MM-DD",
			},
			expected: "2006-01-02",
		},
		{
			name: "YY-M-D",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YY-M-D",
			},
			expected: "06-1-2",
		},
		{
			name: "MM/DD/YYYY",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "MM/DD/YYYY",
			},
			expected: "01/02/2006",
		},
		{
			name: "DD-MM-YYYY",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "DD-MM-YYYY",
			},
			expected: "02-01-2006",
		},
		{
			name: "DD.MM.YYYY",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "DD.MM.YYYY",
			},
			expected: "02.01.2006",
		},
		{
			name: "YYYY/MM/DD",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY/MM/DD",
			},
			expected: "2006/01/02",
		},
		{
			name: "M/D/YY",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "M/D/YY",
			},
			expected: "1/2/06",
		},
		{
			name: "YYYY-M-D",
			spec: table.DateSpec{
				Fields: []table.FieldRef{{Name: "Date"}},
				Format: "YYYY-M-D",
			},
			expected: "2006-1-2",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := tc.spec.GetTimeFormat()
			assert.EqualValues(
				t,
				tc.expected,
				result,
				"Expected time format to match expeced",
			)
		})
	}
}

// TestDateSpec_Validate_TokenCounts nails down exactly how many year, month and
// day tokens a format string may contain. This is the contract those three
// regexes in date.go encode: the year must be a single run of Y that is two or
// four long (YY or YYYY), and the month and day must each be a single run that
// is one or two long. Zero tokens, an odd-length run like YYY, or more than one
// run of the same token must all be rejected. We drive the real
// DateSpec.Validate here, not a copy of the regex, so this proves the behavior
// of the code that actually ships. In every reject case below the field under
// test is the first rule to fail, so the validators for the other fields and
// the length and character whitelist rules never get a chance to mask it.
func TestDateSpec_Validate_TokenCounts(t *testing.T) {
	t.Parallel()

	ctx := table.WithColumns(t.Context(), []string{"Date"})

	const (
		yearErr  = "failed to validate *table.DateSpec: format: Date format does not include the year."
		monthErr = "failed to validate *table.DateSpec: format: Date format does not include the month."
		dayErr   = "failed to validate *table.DateSpec: format: Date format does not include the day of the month."
	)

	assertFormat := func(t *testing.T, format, wantErr string) {
		t.Helper()
		spec := table.DateSpec{
			Fields: []table.FieldRef{
				{
					Name: "Date",
				},
			},
			Format: format,
		}
		err := spec.Validate(ctx)
		if wantErr == "" {
			assert.NoErrorf(t, err, "format %q must be accepted", format)
		} else {
			assert.EqualErrorf(
				t,
				err,
				wantErr,
				"format %q must be rejected for the right reason",
				format,
			)
		}
	}

	t.Run("year must be a single run of two or four", func(t *testing.T) {
		t.Parallel()

		// Hold the month and day tokens valid and vary only the year run.
		assertFormat(t, "-MM-DD", yearErr)      // zero year tokens
		assertFormat(t, "Y-MM-DD", yearErr)     // one Y, too short
		assertFormat(t, "YY-MM-DD", "")         // exactly two, accepted
		assertFormat(t, "YYY-MM-DD", yearErr)   // three, not allowed
		assertFormat(t, "YYYY-MM-DD", "")       // exactly four, accepted
		assertFormat(t, "YYYYY-MM-DD", yearErr) // five, not allowed
		assertFormat(t, "YY-YY-MM-DD", yearErr) // two separate year runs
	})

	t.Run("month must be a single run of one or two", func(t *testing.T) {
		t.Parallel()

		// Year is the longer YYYY here so the month run is the only thing changing.
		assertFormat(t, "YYYY--DD", monthErr)    // zero month tokens
		assertFormat(t, "YYYY-M-DD", "")         // one, accepted
		assertFormat(t, "YYYY-MM-DD", "")        // two, accepted
		assertFormat(t, "YYYY-MMM-DD", monthErr) // three, not allowed
		assertFormat(t, "YYYY-M-M-DD", monthErr) // two separate month runs
	})

	t.Run("day must be a single run of one or two", func(t *testing.T) {
		t.Parallel()

		assertFormat(t, "YYYY-MM-", dayErr)    // zero day tokens
		assertFormat(t, "YYYY-MM-D", "")       // one, accepted
		assertFormat(t, "YYYY-MM-DD", "")      // two, accepted
		assertFormat(t, "YYYY-MM-DDD", dayErr) // three, not allowed
		assertFormat(t, "YYYY-MM-D-D", dayErr) // two separate day runs
	})
}
