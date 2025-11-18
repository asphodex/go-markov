package markov_test

import (
	"context"
	"testing"

	"github.com/asphodex/go-markov"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSubstitutionSystem(t *testing.T) {
	t.Parallel()

	substitutions := []markov.Substitution{
		{In: "1", Out: "2"},
	}

	// with disabled maxSteps constraint
	ss, err := markov.NewSubstitutionSystem(substitutions, 0)
	require.NoError(t, err)
	assert.NotNil(t, ss)
}

func TestSubstitutionSystem_Exec(t *testing.T) {
	t.Parallel()

	substitutions := []markov.Substitution{
		{In: "1", Out: "2"},
		{In: "2", Out: "3"},
	}

	ss, err := markov.NewSubstitutionSystem(substitutions, 0)
	require.NoError(t, err)
	require.NotNil(t, ss)

	output, err := ss.Exec("1")
	require.NoError(t, err)
	assert.Equal(t, "3", output)
}

func TestSubstitutionSystem_ExecCtx_ContextCancellation(t *testing.T) {
	t.Parallel()

	substitutions := []markov.Substitution{
		{In: "1", Out: "2"},
	}

	ss, err := markov.NewSubstitutionSystem(substitutions, 0)
	require.NoError(t, err)
	require.NotNil(t, ss)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	output, err := ss.ExecCtx(ctx, "1")
	require.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, output)
}

func TestSubstitutionSystem_Exec_NoSubstitutions(t *testing.T) {
	t.Parallel()

	ss, err := markov.NewSubstitutionSystem([]markov.Substitution{}, 0)
	require.ErrorIs(t, err, markov.ErrNoSubstitutions)
	require.Nil(t, ss)
}

func TestSubstitutionSystem_Exec_ErrStepsExceeded(t *testing.T) {
	t.Parallel()

	substitutions := []markov.Substitution{
		{In: "1", Out: "2"},
		{In: "2", Out: "3"},
	}

	ss, err := markov.NewSubstitutionSystem(substitutions, 1)
	require.NoError(t, err)
	require.NotNil(t, ss)

	output, err := ss.Exec("1")
	require.ErrorIs(t, err, markov.ErrStepsExceeded)
	assert.Empty(t, output)
}
