package calc

import (
	"bufio"
	"bytes"
	"os"
	"testing"

	"github.com/monetr/monetr/server/internal/calc/internal/fouriertables"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFourierTwiddlesUpToDate(t *testing.T) {
	expected, err := os.ReadFile("fourier_twiddles_amd64.s")
	require.NoError(t, err, "must be able to read the checked in tables")

	var result bytes.Buffer
	writer := bufio.NewWriter(&result)
	fouriertables.Write(writer, FourierSize)
	require.NoError(t, writer.Flush(), "must be able to flush the generated tables")

	assert.Equal(t, string(expected), result.String(), "fourier_twiddles_amd64.s is out of date, run: mise run gen:fourier")
}
