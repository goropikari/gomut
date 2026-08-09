package integration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goropikari/gomut/internal/gomut"
	"github.com/goropikari/gomut/internal/gomut/result"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandRunConfig(t *testing.T) {
	t.Run("given a default config file, it runs with the config values", func(t *testing.T) {
		// Arrange
		root := createConfigFixture(t)
		jsonlPath := filepath.Join(root, "default-config.jsonl")

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{})

		// Assert
		require.NoError(t, err)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "Progress")
		assert.Contains(t, stderr, "Mutation summary")

		records := decodeJSONLRecords(t, mustReadFile(t, jsonlPath))
		require.NotEmpty(t, records)
		assert.Equal(t, "./sample", records[0].Target.Value)

		sarifData, sarifReadErr := os.ReadFile(filepath.Join(root, "default-config.sarif"))
		require.NoError(t, sarifReadErr)
		assert.Contains(t, string(sarifData), `"version": "2.1.0"`)
	})

	t.Run("given an explicit config file path, it loads settings from that file", func(t *testing.T) {
		// Arrange
		root := createConfigFixture(t)
		jsonlPath := filepath.Join(root, "explicit-config.jsonl")

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{"--config", filepath.Join("configs", "gomut.yaml")})

		// Assert
		require.NoError(t, err)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "Mutation summary")

		records := decodeJSONLRecords(t, mustReadFile(t, jsonlPath))
		require.NotEmpty(t, records)
		assert.Equal(t, "./alt", records[0].Target.Value)

		sarifData, sarifReadErr := os.ReadFile(filepath.Join(root, "explicit-config.sarif"))
		require.NoError(t, sarifReadErr)
		assert.Contains(t, string(sarifData), `"version": "2.1.0"`)
	})

	t.Run("given config values and overriding CLI flags, it uses the flags", func(t *testing.T) {
		// Arrange
		root := createConfigFixture(t)
		jsonlPath := filepath.Join(root, "override.jsonl")

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{"./alt", "--jsonl", jsonlPath})

		// Assert
		require.NoError(t, err)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, "Mutation summary")

		records := decodeJSONLRecords(t, mustReadFile(t, jsonlPath))
		require.NotEmpty(t, records)
		assert.Equal(t, "./alt", records[0].Target.Value)
	})

	t.Run("given config progress and an explicit progress flag, it uses the flag", func(t *testing.T) {
		// Arrange
		root := createConfigFixture(t)
		jsonlPath := filepath.Join(root, "progress-override.jsonl")

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{"./sample", "--jsonl", jsonlPath, "--progress=off"})

		// Assert
		require.NoError(t, err)
		assert.Empty(t, stdout)
		assert.NotContains(t, stderr, "Progress")
		assert.Contains(t, stderr, "Mutation summary")

		records := decodeJSONLRecords(t, mustReadFile(t, jsonlPath))
		require.NotEmpty(t, records)
		assert.Equal(t, "./sample", records[0].Target.Value)
	})

	t.Run("given no config file, it still runs with CLI flags", func(t *testing.T) {
		// Arrange
		root := createNoConfigFixture(t)

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{"./sample", "--jsonl"})

		// Assert
		require.NoError(t, err)
		assert.NotEmpty(t, stdout)
		assert.Contains(t, stderr, "Mutation summary")
	})

	t.Run("given no target on the CLI and no config target, it fails with a usage error", func(t *testing.T) {
		// Arrange
		root := createNoConfigFixture(t)

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{"--jsonl"})

		// Assert
		require.Error(t, err)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
		assert.Contains(t, err.Error(), "gomut ./...")
	})

	t.Run("given a malformed config file, it fails with a clear error", func(t *testing.T) {
		// Arrange
		root := createConfigFixture(t)
		require.NoError(t, os.WriteFile(filepath.Join(root, ".gomut.yaml"), []byte("target:\n  mode: [\n"), 0o600))

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{})

		// Assert
		require.Error(t, err)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
		assert.Contains(t, strings.ToLower(err.Error()), "config")
	})
}

func TestCommandInitConfig(t *testing.T) {
	t.Run("given no config file, it creates a loadable starter config", func(t *testing.T) {
		// Arrange
		root := createNoConfigFixture(t)

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{"init"})

		// Assert
		require.NoError(t, err)
		assert.Contains(t, stdout, "Created .gomut.yaml")
		assert.Empty(t, stderr)

		cfg, loadErr := gomut.LoadConfig(filepath.Join(root, ".gomut.yaml"))
		require.NoError(t, loadErr)
		require.NotNil(t, cfg.Target)
		require.NotNil(t, cfg.Target.Mode)
		require.NotNil(t, cfg.Target.Value)
		assert.Equal(t, result.TargetModePackage, *cfg.Target.Mode)
		assert.Equal(t, "./...", *cfg.Target.Value)
		require.NotNil(t, cfg.Timeout)
		assert.Equal(t, "10s", *cfg.Timeout)
		require.NotNil(t, cfg.Progress)
		assert.Equal(t, "auto", *cfg.Progress)
		assert.Equal(t, 0, *cfg.Parallel)
		assert.Equal(t, "mutations.jsonl", *cfg.JSONL)
		assert.Equal(t, "report.html", *cfg.HTML)
		assert.Equal(t, "report.sarif", *cfg.SARIF)
		assert.Equal(t, []string{"killed", "lived", "not-covered", "timed-out", "not-viable"}, cfg.Type)
		require.NotNil(t, cfg.Kind)
		require.NotNil(t, cfg.Kind.Mode)
		assert.Equal(t, "standard", *cfg.Kind.Mode)
		assert.Empty(t, cfg.Kind.Enable)
		assert.Empty(t, cfg.Kind.Disable)
		assert.Equal(t, []string{"*.pb.go", "*_mock.go", "internal/generated"}, cfg.Exclude)
		require.NotNil(t, cfg.Isolation)
		assert.Equal(t, []string{"tmp", "internal/cache/**"}, []string(cfg.Isolation.CopyExclude))
		require.NotNil(t, cfg.Baseline)
		require.NotNil(t, cfg.Baseline.Input)
		require.NotNil(t, cfg.Baseline.Output)
		assert.Equal(t, "baseline-in.jsonl", *cfg.Baseline.Input)
		assert.Equal(t, "baseline-out.jsonl", *cfg.Baseline.Output)
	})

	t.Run("given an existing config file, it preserves it unless forced", func(t *testing.T) {
		// Arrange
		root := createNoConfigFixture(t)
		path := filepath.Join(root, ".gomut.yaml")
		original := []byte("target:\n  mode: package\n  value: ./sample\n")
		require.NoError(t, os.WriteFile(path, original, 0o600))

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{"init"})

		// Assert
		require.Error(t, err)
		assert.Empty(t, stdout)
		assert.Empty(t, stderr)
		assert.Contains(t, err.Error(), "--force")
		assert.Equal(t, string(original), mustReadFile(t, path))
	})

	t.Run("given an existing config file and force, it replaces it", func(t *testing.T) {
		// Arrange
		root := createNoConfigFixture(t)
		path := filepath.Join(root, ".gomut.yaml")
		require.NoError(t, os.WriteFile(path, []byte("target: {}\n"), 0o600))

		// Act
		stdout, stderr, err := runCommandInDir(t, root, []string{"init", "--force"})

		// Assert
		require.NoError(t, err)
		assert.Contains(t, stdout, "Created .gomut.yaml")
		assert.Empty(t, stderr)
		assert.Contains(t, string(mustReadFile(t, path)), "value: ./...")
	})
}

func createConfigFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/configtest\n\ngo 1.26\n"), 0o600))

	writeConfigFixturePackage(t, root, "sample")
	writeConfigFixturePackage(t, root, "alt")

	require.NoError(t, os.MkdirAll(filepath.Join(root, "configs"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, ".gomut.yaml"), []byte(`target:
  mode: package
  value: ./sample
timeout: 10s
progress: on
jsonl: default-config.jsonl
sarif: default-config.sarif
`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "configs", "gomut.yaml"), []byte(`target:
  mode: package
  value: ./alt
timeout: 20s
progress: off
jsonl: explicit-config.jsonl
sarif: explicit-config.sarif
`), 0o600))

	return root
}

func createNoConfigFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()

	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/noconfigtest\n\ngo 1.26\n"), 0o600))
	writeConfigFixturePackage(t, root, "sample")

	return root
}

func writeConfigFixturePackage(t *testing.T, root, pkg string) {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Join(root, pkg), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, pkg, pkg+".go"), []byte(`package `+pkg+`

func IsAtLeast(age int) bool {
	return age >= 18
}

func Double(value int) int {
	return value + value
}

func KeepCommonBits(mask, flag uint8) uint8 {
	return mask & flag
}

func Greeting() string {
	return "hello"
}
`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, pkg, pkg+"_test.go"), []byte(`package `+pkg+`

import "testing"

func TestIsAtLeast(t *testing.T) {
	if !IsAtLeast(20) {
		t.Fatal("expected adult input to be accepted")
	}
}

func TestDouble(t *testing.T) {
	if got := Double(2); got != 4 {
		t.Fatalf("expected double to be 4, got %d", got)
	}
}

func TestKeepCommonBits(t *testing.T) {
	if got := KeepCommonBits(0b1101, 0b1011); got != 0b1001 {
		t.Fatalf("expected common bits to be kept, got %08b", got)
	}
}

func TestGreeting(t *testing.T) {
	if got := Greeting(); got != "hello" {
		t.Fatalf("expected greeting to be hello, got %q", got)
	}
}
`), 0o600))
}

func mustReadFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return string(data)
}
