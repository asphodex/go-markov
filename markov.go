package markov

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type SubstitutionSystem struct {
	substitutions []Substitution
	maxSteps      uint
}

type Substitution struct {
	In, Out string
}

// NewSubstitutionSystem creates a new substitution system with the given substitutions and maximum steps limit.
func NewSubstitutionSystem(
	substitutions []Substitution,
	maxSteps uint, // pass 0 to disable
) (*SubstitutionSystem, error) {
	if len(substitutions) == 0 {
		return nil, ErrNoSubstitutions
	}

	subs := make([]Substitution, 0, len(substitutions))
	copy(subs, substitutions)

	return &SubstitutionSystem{
		substitutions: substitutions,
		maxSteps:      maxSteps,
	}, nil
}

var (
	// ErrNoSubstitutions is returned when attempting to execute a substitution system with no substitutions defined.
	ErrNoSubstitutions = errors.New("no substitutions")

	// ErrStepsExceeded is returned when the number of substitution steps exceeds the maximum allowed limit.
	ErrStepsExceeded = errors.New("steps exceeded")
)

// Exec executes the substitution system on the given input string using a background context.
func (s *SubstitutionSystem) Exec(input string) (string, error) {
	return s.ExecCtx(context.Background(), input)
}

// ExecCtx executes the substitution system on the given input string with context support for cancellation
// Returns the final output after all substitutions or an error if no substitutions are defined,
// maximum steps are exceeded, or context is cancelled.
func (s *SubstitutionSystem) ExecCtx(ctx context.Context, input string) (string, error) {
	var (
		steps  uint
		output = input
	)

	i := 0

	for {
		if ctx.Err() != nil {
			return "", ctx.Err() //nolint:wrapcheck
		}

		if i >= len(s.substitutions) {
			return output, nil
		}

		substitution := s.substitutions[i]

		if !strings.Contains(output, substitution.In) {
			i++
			continue
		}

		output = strings.Replace(output, substitution.In, substitution.Out, 1)

		// terminal substitution
		if strings.Contains(substitution.Out, ".") {
			// remove '.' from output
			output = strings.Replace(output, ".", "", 1)
			break
		}

		if s.maxSteps > 0 && steps >= s.maxSteps {
			return "", fmt.Errorf("%w: stopped at %d substitution", ErrStepsExceeded, i)
		}

		steps++
		i = 0
	}

	return output, nil
}
