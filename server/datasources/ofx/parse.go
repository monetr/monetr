package ofx

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/elliotcourant/gofx"
	"github.com/monetr/monetr/server/currency"
	"github.com/monetr/monetr/server/internal/myownsanity"
	"github.com/pkg/errors"
	"golang.org/x/text/encoding/ianaindex"
)

const (
	// parseTimeout is the most time we'll spend parsing a single OFX file. A
	// real file should parse in like a few milliseconds, so if we hit this then
	// something is very wrong with the file.
	parseTimeout = 1 * time.Minute
)

var (
	ofxDateRegex = regexp.MustCompile(
		`^(?<timestamp>(?:\d{14}|\d{8})(?:\.\d{3})?)`,
	)
	ofxDateFormats = []string{
		"20060102150405.000",
		"20060102150405",
		"20060102",
	}
)

func ParseFile(ctx context.Context, reader io.Reader) (*gofx.OFX, error) {
	xmlBytes, err := io.ReadAll(reader)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to read all of the OFX data from the reader",
		)
	}

	// Go can't just kill the parse when this times out, so the tokenizer and the
	// XML reader below both check the context as they go.
	ctx, cancel := context.WithTimeout(ctx, parseTimeout)
	defer cancel()

	ofx, err := parseInner(ctx, bytes.NewReader(xmlBytes))
	if err != nil {
		tokens, err := Tokenize(ctx, xmlBytes)
		if err != nil {
			return nil, errors.Wrap(err, "failed to parse")
		}
		xmlBytes = ConvertOFXToXML(tokens)
		ofx, err = parseInner(ctx, bytes.NewReader(xmlBytes))
		if err != nil {
			return nil, errors.Wrap(err, "failed to parse OFX")
		}
	}

	return ofx, nil
}

// contextReader will stop returning data once the context is done, this way
// the XML decoder will stop pretty much right away if we time out.
type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (c contextReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.reader.Read(p)
}

func parseInner(ctx context.Context, reader io.Reader) (*gofx.OFX, error) {
	var ofx gofx.OFX
	decoder := xml.NewDecoder(contextReader{
		ctx:    ctx,
		reader: reader,
	})
	decoder.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		enc, err := ianaindex.IANA.Encoding(charset)
		if err != nil {
			return nil, errors.Wrapf(
				err,
				"failed to decode charset %s",
				charset,
			)
		}

		return enc.NewDecoder().Reader(input), nil
	}
	if err := decoder.Decode(&ofx); err != nil {
		return nil, errors.Wrap(err, "failed to decode OFX file as XML")
	}

	return &ofx, nil
}

func ParseDate(input string, timezone *time.Location) (time.Time, error) {
	matches := ofxDateRegex.FindAllString(input, -1)
	if len(matches) != 1 {
		return time.Time{}, errors.Errorf(
			"failed to parse OFX timestamp [%s], found %d matching patterns",
			input,
			len(matches),
		)
	}

	// We know that matches has exactly one item. Overwrite our input variable
	// with our "cleaned" version.
	input = matches[0]

	// Attempt to parse the input in all of the known formats that monetr can
	// handle.
	for _, format := range ofxDateFormats {
		result, err := time.ParseInLocation(format, input, timezone)
		if err != nil {
			continue
		}

		return result, nil
	}

	// If none of the formats are valid then return an error, if you are a user
	// reading this code and you see this error please open a bug issue on github
	// so we can add support for more date formats.
	return time.Time{}, errors.Errorf(
		"failed to parse OFX timestamp [%s], unknown format",
		input,
	)
}

// ParseAmount takes an amount from an OFX file and a currency code and returns
// an int64 representing the amount in the smallest unit of that currency. OFX
// files can have blank amounts, those are treated as zero.
func ParseAmount(input, currencyCode string) (int64, error) {
	if strings.TrimSpace(input) == "" {
		return 0, nil
	}

	// OFX amounts always use . for the decimal, which is what en gives us
	amountCurrency, err := currency.GetCurrency("en", currencyCode)
	if err != nil {
		return 0, errors.Wrapf(
			err,
			"failed to get currency information [%s]",
			currencyCode,
		)
	}

	return currency.ParseCurrency(input, amountCurrency)
}

// ParseTransactionAmount takes an OFX transaction object and a currency code
// and returns an int64 representing the amount as a whole number, or an error
// if the value cannot be parsed.
func ParseTransactionAmount(
	transaction gofx.StatementTransaction,
	txnCurrency string,
) (int64, error) {
	amount, err := ParseAmount(transaction.TRNAMT, txnCurrency)
	if err != nil {
		return 0, err
	}

	switch {
	case strings.EqualFold(transaction.TRNTYPE, "DEBIT"):
		return myownsanity.Abs(amount), nil
	case strings.EqualFold(transaction.TRNTYPE, "CREDIT"):
		// Credits are represented as negative in monetr.
		return myownsanity.Abs(amount) * -1, nil
	default:
		return amount, nil
	}
}
