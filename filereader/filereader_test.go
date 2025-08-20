package filereader_test

import (
	"context"
	"github.com/asphodex/go-markov"
	"github.com/asphodex/go-markov/filereader"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"path/filepath"
	"strings"
	"testing"
)

//nolint:paralleltest
func TestReadFileCtx_ValidFiles(t *testing.T) {
	expected := []markov.Substitution{
		{In: "*", Out: "_+"},
		{In: "1_", Out: "_11"},
		{In: "_1", Out: ""},
		{In: "+", Out: "-#"},
		{In: "#1", Out: "111#"},
		{In: "11#", Out: "111"},
		{In: "-1", Out: "0@"},
		{In: "@1", Out: "@0"},
		{In: "@0", Out: "0@"},
		{In: "@", Out: "|"},
		{In: "10", Out: ""},
		{In: "0000|", Out: "|1"},
		{In: "1|", Out: "1|"},
		{In: "0", Out: "0"},
		{In: "|1", Out: "11."},
		{In: "1", Out: "1"},
		{In: "|", Out: "1."},
	}

	tt := []struct {
		name     string
		filename string
	}{
		{"ValidFile", "valid.nma"},
		{"ValidFileWithInput", "valid_with_input.nma"},
		{"ValidFileWithComment", "valid_with_comment.nma"},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			testFilePath := filepath.Join("testdata", tc.filename)
			assert.FileExists(t, testFilePath)

			ctx := context.Background()
			substitutions, err := filereader.ReadFileCtx(ctx, testFilePath)
			require.NoError(t, err)
			assert.Equal(t, expected, substitutions)
		})
	}
}

func TestReadFileCtx_InvalidFile(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	substitutions, err := filereader.ReadFileCtx(ctx, "")
	require.Error(t, err)
	assert.Nil(t, substitutions)
}

func TestReadFileCtx_EmptyFile(t *testing.T) {
	t.Parallel()

	fileData := ""

	ctx := context.Background()
	substitutions, err := filereader.ReadCtx(ctx, strings.NewReader(fileData))
	require.NoError(t, err)
	assert.Zero(t, substitutions)
}

//nolint:paralleltest
func TestReadCtx_ContextCancellation(t *testing.T) {
	testFilePath := filepath.Join("testdata", "valid.nma")
	assert.FileExists(t, testFilePath)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	substitutions, err := filereader.ReadFileCtx(ctx, testFilePath)
	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, substitutions)
}
