// Package filereader reads the substitution system from .nma files,
// which have the following format:
// 1. Comment on the substitution system
// 2. Saved input
// 3. Substitutions in the format:
// <in>\t<out>\t<comment>\n
package filereader

import (
	"bufio"
	"context"
	"fmt"
	"github.com/asphodex/go-markov"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ReadFileCtx reads substitutions from a file at the given filepath with context support.
// It opens the file and delegates to ReadCtx for parsing.
func ReadFileCtx(ctx context.Context, filePath string) ([]markov.Substitution, error) {
	path := filepath.Clean(filePath)

	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("file %q does not exist: %w", path, err)
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file %q: %w", path, err)
	}

	defer func() {
		_ = file.Close()
	}()

	return ReadCtx(ctx, file)
}

// ReadCtx reads substitutions from an io.Reader with context support for cancellation.
// It parses .nma format files and extracts markov substitutions from tab-separated lines.
func ReadCtx(ctx context.Context, r io.Reader) ([]markov.Substitution, error) {
	const substitutionFieldsCount = 3

	scanner := bufio.NewScanner(r)

	var (
		substitutions []markov.Substitution
		inScope       bool
	)

	for scanner.Scan() {
		if ctx.Err() != nil {
			return nil, ctx.Err() //nolint:wrapcheck
		}

		line := scanner.Text()

		parts := strings.Split(line, "\t")
		if len(parts) != substitutionFieldsCount {
			continue
		}

		if !inScope {
			// the first line with substitution has specific symbol
			if idx := strings.LastIndexByte(parts[0], '\x00'); idx != -1 {
				// just cut it
				parts[0] = parts[0][idx+1:]
				inScope = true
			} else {
				continue
			}
		}

		// invalid IN
		if parts[0] == "" {
			continue
		}

		substitutions = append(substitutions, markov.Substitution{
			In:  parts[0],
			Out: parts[1],
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read substitutions: %w", err)
	}

	return substitutions, nil
}
