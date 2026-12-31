// Command gen writes fourier_twiddles_amd64.s, the lookup tables that the
// assembly fast Fourier transforms read. The tables themselves come from
// fouriertables.
package main

import (
	"bufio"
	"bytes"
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/monetr/monetr/server/internal/calc/internal/fouriertables"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("gen: ")

	size := flag.Int("size", 4096, "number of points the transform is built for, must be a power of four")
	output := flag.String("output", "fourier_twiddles_amd64.s", "path of the assembly file to write")
	flag.Parse()

	// Generate everything before touching the output, this way a bad size or a
	// panic in fouriertables doesn't leave a half written table behind.
	var tables bytes.Buffer
	writer := bufio.NewWriter(&tables)
	twiddleBytes, scatterBytes := fouriertables.Write(writer, *size)
	if err := writer.Flush(); err != nil {
		log.Fatalf("could not buffer the tables: %v", err)
	}

	if err := os.WriteFile(*output, tables.Bytes(), 0o644); err != nil {
		log.Fatalf("could not write %s: %v", *output, err)
	}

	log.Printf(
		"wrote %s for %d points, %d bytes of twiddle factors and %d bytes of scatter offsets",
		filepath.Base(*output), *size, twiddleBytes, scatterBytes,
	)
}
