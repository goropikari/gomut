package integration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/goropikari/gomut/internal/gomut/result"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandRunCoverage(t *testing.T) {
	t.Run("it includes only mutations inside executed coverage blocks", func(t *testing.T) {
		// Arrange
		root := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/coveragetest\n\ngo 1.26\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "score.go"), []byte(`package score

func Score(a, b int) int {
	if a < b { return a + b }; return a - b
}

func Unused(a, b int) int {
	return a * b
}
`), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "config.go"), []byte("package score\n\nvar Enabled = true\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "score_test.go"), []byte(`package score

import "testing"

func TestScore(t *testing.T) {
	if Score(1, 2) != 3 {
		t.Fatal("expected sum")
	}
}
`), 0o600))

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{".", "--mode=all", "--jsonl", "--progress=off"})

		// Assert
		require.NoError(t, err)
		records := decodeJSONLRecords(t, stdout)

		var originals []string

		for _, record := range records {
			assert.Equal(t, "score.go", record.Mutation.File)
			assert.Equal(t, 4, record.Mutation.Line)
			assert.NotEqual(t, result.MutationResultNotCovered, record.Mutation.Result)
			originals = append(originals, record.Mutation.Original)
		}

		assert.ElementsMatch(t, []string{"<", "a < b", "+"}, originals)
		assert.Contains(t, stderr, "  total: 3\n")
	})
}
